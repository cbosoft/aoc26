package main

import (
	"slices"
	"testing"
)

func TestDijkstras(t *testing.T) {
	grid := newGrid()

	// 0 1 2
	// 3 4 5
	// 6 7 8
	grid.build_line("0-1,3")
	grid.build_line("1-0,4,2")
	grid.build_line("2-1,5")
	grid.build_line("3-0,4,6")
	grid.build_line("4-1,3,5,7")
	grid.build_line("5-2,4,8")
	grid.build_line("6-3,7")
	grid.build_line("7-6,4,8")
	grid.build_line("8-7,5")

	path, _ := grid.dijkstras(6, 8)
	expected := []int { 6, 7, 8 }
	if !slices.Equal(path, expected) {
		t.Error("bad path from 0 to 2, got", path, "expected", expected)
	}
}
