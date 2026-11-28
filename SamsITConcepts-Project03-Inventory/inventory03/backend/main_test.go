package main

import "testing"

func TestValid(t *testing.T) {
	m := Movement{"1234567890123456", "SKU1", 5, "delivery"}
	if !valid(m) {
		t.Fatal("valid rejected")
	}
	m.Delta = 0
	if valid(m) {
		t.Fatal("zero accepted")
	}
	m.Delta = -10001
	if valid(m) {
		t.Fatal("oversize accepted")
	}
}
