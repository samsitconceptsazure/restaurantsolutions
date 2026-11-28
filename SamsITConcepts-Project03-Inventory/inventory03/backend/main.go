package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	_ "github.com/jackc/pgx/v5/stdlib"
	"log/slog"
	"net/http"
	"os"
	"sync/atomic"
	"time"
)

var db *sql.DB
var requests, failures atomic.Uint64
var errStock = errors.New("insufficient stock or invalid SKU")

type Product struct {
	SKU     string `json:"sku"`
	Name    string `json:"name"`
	Stock   int    `json:"stock"`
	Reorder int    `json:"reorder"`
}
type Movement struct {
	ID     string `json:"id"`
	SKU    string `json:"sku"`
	Delta  int    `json:"delta"`
	Reason string `json:"reason"`
}

func valid(m Movement) bool {
	return len(m.ID) >= 16 && len(m.ID) <= 80 && len(m.SKU) > 0 && len(m.SKU) <= 40 && m.Delta != 0 && m.Delta >= -10000 && m.Delta <= 10000 && len(m.Reason) > 0 && len(m.Reason) <= 200
}
func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, status int, msg string) {
	if status >= 500 {
		failures.Add(1)
	}
	reply(w, status, map[string]string{"error": msg})
}
func move(ctx context.Context, m Movement) error {
	tx, e := db.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	r, e := tx.ExecContext(ctx, `INSERT INTO movements(id,sku,delta,reason) VALUES($1,$2,$3,$4) ON CONFLICT(id) DO NOTHING`, m.ID, m.SKU, m.Delta, m.Reason)
	if e != nil {
		return e
	}
	n, _ := r.RowsAffected()
	if n == 0 {
		var old Movement
		e = tx.QueryRowContext(ctx, `SELECT sku,delta,reason FROM movements WHERE id=$1`, m.ID).Scan(&old.SKU, &old.Delta, &old.Reason)
		if e != nil {
			return e
		}
		if old.SKU != m.SKU || old.Delta != m.Delta || old.Reason != m.Reason {
			return errStock
		}
		return tx.Commit()
	}
	r, e = tx.ExecContext(ctx, `UPDATE products SET stock=stock+$2 WHERE sku=$1 AND stock+$2 BETWEEN 0 AND 100000000`, m.SKU, m.Delta)
	if e != nil {
		return e
	}
	n, _ = r.RowsAffected()
	if n != 1 {
		return errStock
	}
	return tx.Commit()
}
func main() {
	var e error
	db, e = sql.Open("pgx", os.Getenv("DATABASE_URL"))
	if e != nil {
		panic(e)
	}
	db.SetMaxOpenConns(10)
	defer db.Close()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		if db.PingContext(r.Context()) != nil {
			fail(w, 503, "database unavailable")
			return
		}
		reply(w, 200, map[string]string{"status": "ready"})
	})
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "# TYPE inventory_requests_total counter\ninventory_requests_total %d\n# TYPE inventory_errors_total counter\ninventory_errors_total %d\n", requests.Load(), failures.Load())
	})
	mux.HandleFunc("GET /api/products", func(w http.ResponseWriter, r *http.Request) {
		rows, e := db.QueryContext(r.Context(), `SELECT sku,name,stock,reorder FROM products ORDER BY sku`)
		if e != nil {
			fail(w, 503, "database unavailable")
			return
		}
		defer rows.Close()
		out := []Product{}
		for rows.Next() {
			var p Product
			if rows.Scan(&p.SKU, &p.Name, &p.Stock, &p.Reorder) != nil {
				fail(w, 500, "query failed")
				return
			}
			out = append(out, p)
		}
		if rows.Err() != nil {
			fail(w, 503, "query failed")
			return
		}
		reply(w, 200, out)
	})
	mux.HandleFunc("GET /api/movements", func(w http.ResponseWriter, r *http.Request) {
		rows, e := db.QueryContext(r.Context(), `SELECT id,sku,delta,reason FROM movements ORDER BY created_at DESC LIMIT 100`)
		if e != nil {
			fail(w, 503, "database unavailable")
			return
		}
		defer rows.Close()
		out := []Movement{}
		for rows.Next() {
			var m Movement
			if rows.Scan(&m.ID, &m.SKU, &m.Delta, &m.Reason) != nil {
				fail(w, 500, "query failed")
				return
			}
			out = append(out, m)
		}
		if rows.Err() != nil {
			fail(w, 503, "query failed")
			return
		}
		reply(w, 200, out)
	})
	mux.HandleFunc("POST /api/movements", func(w http.ResponseWriter, r *http.Request) {
		key := os.Getenv("WRITE_KEY")
		if key == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Lab-Key")), []byte(key)) != 1 {
			fail(w, 401, "invalid key")
			return
		}
		var m Movement
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
		d.DisallowUnknownFields()
		if d.Decode(&m) != nil || !valid(m) {
			fail(w, 400, "invalid movement")
			return
		}
		if e := move(r.Context(), m); e != nil {
			if errors.Is(e, errStock) {
				fail(w, 409, e.Error())
			} else {
				fail(w, 503, "movement failed; retry same ID")
			}
			return
		}
		reply(w, 200, m)
	})
	srv := http.Server{Addr: ":8080", ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		start := time.Now()
		b := make([]byte, 8)
		rand.Read(b)
		id := hex.EncodeToString(b)
		w.Header().Set("X-Request-ID", id)
		ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
		defer cancel()
		mux.ServeHTTP(w, r.WithContext(ctx))
		slog.Info("request", "id", id, "method", r.Method, "path", r.URL.Path, "ms", time.Since(start).Milliseconds())
	})}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	panic(srv.ListenAndServe())
}
