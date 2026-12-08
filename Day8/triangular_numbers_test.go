package main

import "testing"


func TestTriangularDegree(t *testing.T) {
	num := 10
	degree := get_triangular_degree(num)
	if degree != 4 {
		t.Fail()
	}

	if num != get_triangular_number(degree) {
		t.Fail()
	}
}
