package main

import "testing"

func TestCalculation(t *testing.T) {
	r, e := calculate(Order{[]Item{{"tea", 2}}, 10, "cash"})
	if e != nil || r.Total != 2835 {
		t.Fatalf("%+v %v", r, e)
	}
}
func TestInvalid(t *testing.T) {
	for _, o := range []Order{{}, {[]Item{{"tea", -1}}, 0, "cash"}, {[]Item{{"tea", 1}}, 11, "cash"}} {
		if _, e := calculate(o); e == nil {
			t.Fatal("accepted invalid order")
		}
	}
}
