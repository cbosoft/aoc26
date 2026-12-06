package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strings"
)


func part1() {
	r := bufio.NewReader(os.Stdin)
	grid := newGrid()
	for {
		line, err := r.ReadString('\n')
		if (err != nil) { break }

		grid.build_line(strings.TrimSpace(line))
	}

	n_nodes := len(grid.nodes)
	side_length := int(math.Sqrt(float64(n_nodes)))
	half_side := (side_length - 1) / 2;

	corners := make([]int, 0)
	for node, nbrs := range grid.nodes {
		if len(nbrs) == 2 {
			corners = append(corners, node)
		}
	}

	midps := make([]int, 0)
	for i, c := range corners {
		for j, d := range corners {
			if j >= i { break }
			p, err := grid.dijkstras(c, d)
			if (err == nil) && (len(p) == side_length) {
				midps = append(midps, p[half_side])
			}
		}
	}

	top := midps[0]
	right := midps[1]
	left := midps[2]
	bottom := midps[3]

	h, err := grid.dijkstras(top, bottom)
	if err != nil { panic(err.Error()) }

	w, err := grid.dijkstras(right, left)
	if err != nil { panic(err.Error()) }

	if len(h) != len(w) {
		right, bottom := bottom, right
		h, err = grid.dijkstras(top, bottom)
		if err != nil { panic(err.Error()) }

		w, err = grid.dijkstras(right, left)
		if err != nil { panic(err.Error()) }
	}

	centre := h[half_side]
	if centre != w[half_side] {
		panic("check centre failed")
	}

	fmt.Println("Centre", centre)
	
}
