package main

import "testing"

func TestSetUnion(t *testing.T) {
	p := newSetFromValues(1, 2, 3)
	q := newSetFromValues(4, 5, 6)
	r := p.union(q)

	s := newSetFromValues(1, 2, 3, 4, 5, 6)

	if !r.eq(s) {
		t.FailNow()
	}
}


func TestSetIntersection(t *testing.T) {
	p := newSetFromValues(1, 2)
	q := newSetFromValues(1, 5, 6)
	r := p.intersection(q)

	s := newSetFromValues(1)

	if !r.eq(s) {
		t.FailNow()
	}
}
