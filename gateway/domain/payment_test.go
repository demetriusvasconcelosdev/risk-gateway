package domain

import "testing"

func TestSingleReview(t *testing.T) {
	p, e := New(Order{"id", 150, "novo"})
	if e != nil || p.Review("aprovado") != Conflict {
		t.Fatal(p)
	}
	p.State = "revisão"
	if p.Review("aprovado") != nil || p.Review("recusado") != Conflict {
		t.Fatal(p)
	}
}
func TestLimit(t *testing.T) {
	if _, e := New(Order{"id", 10000001, "novo"}); e != Invalid {
		t.Fatal(e)
	}
}
