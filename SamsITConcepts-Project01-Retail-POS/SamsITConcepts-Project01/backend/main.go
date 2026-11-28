package main

import (
	"bytes"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync/atomic"
	"time"
)

type Product struct {
	ID       string `json:"_id"`
	Name     string `json:"name"`
	Price    int    `json:"price"`
	Category string `json:"category"`
}

var products = []Product{{"tea", "Tea", 1500, "Drinks"}, {"coffee", "Coffee", 3500, "Drinks"}, {"water", "Water", 2000, "Drinks"}, {"chips", "Chips", 3000, "Snacks"}, {"bread", "Bread", 4500, "Grocery"}, {"milk", "Milk", 6000, "Grocery"}, {"biscuit", "Biscuits", 2500, "Snacks"}, {"juice", "Juice", 5000, "Drinks"}}

type Item struct {
	ID  string `json:"id"`
	Qty int    `json:"qty"`
}
type Order struct {
	Items    []Item `json:"items"`
	Discount int    `json:"discount"`
	Payment  string `json:"payment"`
}
type Receipt struct {
	ID       string `json:"_id"`
	Kind     string `json:"kind"`
	Order    Order  `json:"order"`
	Subtotal int    `json:"subtotal"`
	Discount int    `json:"discount"`
	Tax      int    `json:"tax"`
	Total    int    `json:"total"`
	Created  string `json:"created"`
}

var client = &http.Client{Timeout: 3 * time.Second}
var requests, failures, cacheHits atomic.Int64

func couch(method, path string, v any) (int, []byte, error) {
	var b []byte
	if v != nil {
		b, _ = json.Marshal(v)
	}
	r, e := http.NewRequest(method, os.Getenv("COUCH_URL")+path, bytes.NewReader(b))
	if e != nil {
		return 0, nil, e
	}
	r.SetBasicAuth(os.Getenv("COUCH_USER"), os.Getenv("COUCH_PASSWORD"))
	r.Header.Set("Content-Type", "application/json")
	resp, e := client.Do(r)
	if e != nil {
		return 0, nil, e
	}
	defer resp.Body.Close()
	data, e := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	return resp.StatusCode, data, e
}
func redis(args ...string) (string, error) {
	c, e := net.DialTimeout("tcp", os.Getenv("REDIS_ADDR"), 300*time.Millisecond)
	if e != nil {
		return "", e
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(500 * time.Millisecond))
	var b strings.Builder
	fmt.Fprintf(&b, "*%d\r\n", len(args))
	for _, a := range args {
		fmt.Fprintf(&b, "$%d\r\n%s\r\n", len(a), a)
	}
	_, e = io.WriteString(c, b.String())
	if e != nil {
		return "", e
	}
	buf := make([]byte, 4096)
	n, e := c.Read(buf)
	return string(buf[:n]), e
}
func calculate(o Order) (Receipt, error) {
	r := Receipt{Kind: "receipt", Order: o}
	if len(o.Items) == 0 || len(o.Items) > 30 || o.Discount < 0 || o.Discount > 10 || (o.Payment != "cash" && o.Payment != "mock-card") {
		return r, fmt.Errorf("invalid order")
	}
	for _, i := range o.Items {
		found := false
		for _, p := range products {
			if p.ID == i.ID && i.Qty > 0 && i.Qty <= 99 {
				r.Subtotal += p.Price * i.Qty
				found = true
				break
			}
		}
		if !found {
			return r, fmt.Errorf("invalid item")
		}
	}
	r.Discount = r.Subtotal * o.Discount / 100
	r.Tax = (r.Subtotal - r.Discount) * 5 / 100
	r.Total = r.Subtotal - r.Discount + r.Tax
	return r, nil
}
func send(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
func errout(w http.ResponseWriter, s int, msg string) {
	if s >= 500 {
		failures.Add(1)
	}
	send(w, s, map[string]string{"error": msg})
}
func main() {
	for i := 0; i < 60; i++ {
		s, _, _ := couch("PUT", "/pos", nil)
		if s == 201 || s == 202 || s == 412 {
			break
		}
		if i == 59 {
			panic("database unavailable")
		}
		time.Sleep(time.Second)
	}
	for _, p := range products {
		couch("PUT", "/pos/"+p.ID, p)
	}
	m := http.NewServeMux()
	m.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		s, _, _ := couch("GET", "/pos", nil)
		if s != 200 {
			errout(w, 503, "database unavailable")
			return
		}
		send(w, 200, map[string]string{"status": "ready"})
	})
	m.HandleFunc("GET /metrics", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "pos_requests_total %d\npos_failures_total %d\npos_cache_hits_total %d\n", requests.Load(), failures.Load(), cacheHits.Load())
	})
	m.HandleFunc("GET /api/products", func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		v, e := redis("GET", "catalog")
		if e == nil && strings.HasPrefix(v, "$") && !strings.HasPrefix(v, "$-1") {
			parts := strings.SplitN(v, "\r\n", 3)
			if len(parts) == 3 && json.Valid([]byte(parts[1])) {
				cacheHits.Add(1)
				w.Header().Set("Content-Type", "application/json")
				w.Write([]byte(parts[1]))
				return
			}
		}
		b, _ := json.Marshal(products)
		redis("SET", "catalog", string(b), "EX", "60")
		send(w, 200, products)
	})
	m.HandleFunc("POST /api/checkout", func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Lab-Key")), []byte(os.Getenv("LAB_KEY"))) != 1 || os.Getenv("LAB_KEY") == "" {
			errout(w, 401, "invalid lab key")
			return
		}
		id := r.Header.Get("Idempotency-Key")
		if !regexp.MustCompile(`^[a-zA-Z0-9-]{8,80}$`).MatchString(id) {
			errout(w, 400, "invalid idempotency key")
			return
		}
		var o Order
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384))
		d.DisallowUnknownFields()
		if d.Decode(&o) != nil {
			errout(w, 400, "invalid JSON")
			return
		}
		receipt, e := calculate(o)
		if e != nil {
			errout(w, 400, e.Error())
			return
		}
		receipt.ID = "receipt-" + id
		receipt.Created = time.Now().UTC().Format(time.RFC3339)
		s, _, e := couch("PUT", "/pos/"+receipt.ID, receipt)
		if e == nil && (s == 201 || s == 202) {
			send(w, 201, receipt)
			return
		}
		if s == 409 {
			_, b, e := couch("GET", "/pos/"+receipt.ID, nil)
			var old Receipt
			if e == nil && json.Unmarshal(b, &old) == nil {
				a, _ := json.Marshal(old.Order)
				z, _ := json.Marshal(o)
				if bytes.Equal(a, z) {
					send(w, 200, old)
					return
				}
				errout(w, 409, "key already used for different order")
				return
			}
		}
		errout(w, 503, "receipt not confirmed; retry same key")
	})
	srv := &http.Server{Addr: ":8080", ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		m.ServeHTTP(w, r)
		slog.New(slog.NewJSONHandler(os.Stdout, nil)).Info("request", "method", r.Method, "path", r.URL.Path, "duration_ms", time.Since(start).Milliseconds())
	})}
	panic(srv.ListenAndServe())
}
