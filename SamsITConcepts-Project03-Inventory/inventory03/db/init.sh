#!/bin/bash
set -eu
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" -v app_password="$APP_PASSWORD" <<'SQL'
CREATE ROLE inventory_app LOGIN PASSWORD :'app_password';
CREATE TABLE products(sku text PRIMARY KEY,name text NOT NULL,stock integer NOT NULL CHECK(stock>=0),reorder integer NOT NULL CHECK(reorder>=0));
CREATE TABLE movements(id text PRIMARY KEY,sku text REFERENCES products(sku),delta integer NOT NULL CHECK(delta<>0),reason text NOT NULL,created_at timestamptz NOT NULL DEFAULT now());
INSERT INTO products VALUES ('SKU001','Rice 1kg',80,20),('SKU002','Milk 500ml',12,15),('SKU003','Coffee 200g',40,10),('SKU004','Bread',8,12),('SKU005','Soap',55,15),('SKU006','Tea 250g',32,10);
GRANT CONNECT ON DATABASE inventory TO inventory_app;
GRANT USAGE ON SCHEMA public TO inventory_app;
GRANT SELECT ON products,movements TO inventory_app;
GRANT UPDATE(stock) ON products TO inventory_app;
GRANT INSERT ON movements TO inventory_app;
SQL
