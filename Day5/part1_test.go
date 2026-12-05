package main

import (
	"testing"
)

func TestParse(t *testing.T) {
	input := "0"
	value := input
	ops := parse_ops("[9] [/2]")
	expected_results := []string{
		"9",
		"4",
	}

	for i, op := range ops {
		value = op(value)
		if value != expected_results[i] {
			t.FailNow()
		}
	}
}


func TestTest(t *testing.T) {
	ops := parse_ops("[9] [*9] [/2] [1->9] [oct] [bksp]")
	possibilities := get_set_possible_outputs(ops)

	sum := 0
	for p := range possibilities {
		sum += p
	}

	if sum != 4268 {
		t.Errorf("Expected sum of possible values of 4268, got %d", sum)
	}
}
