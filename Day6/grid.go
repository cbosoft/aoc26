package main

import (
	"errors"
	"strconv"
	"strings"
	"slices"
)

type Grid struct {
	nodes map[int]Set
}

func newGrid() Grid {
	return Grid {
		make(map[int]Set),
	}
}

func (g *Grid) build_line(s string) {
	parts := strings.SplitN(s, "-", 2);
	node, err := strconv.Atoi(parts[0])
	if err != nil { panic("!") }
	if g.nodes[node] == nil {
		g.nodes[node] = newSet()
	}

	for nbr_str := range strings.SplitSeq(parts[1], ",") {
		nbr, err := strconv.Atoi(nbr_str)
		if err != nil { panic("!") }

		if g.nodes[nbr] == nil {
			g.nodes[nbr] = newSet()
		}

		g.nodes[node].add(nbr)
		g.nodes[nbr].add(node)
	}
}

func (g *Grid) dijkstras(source, target int) ([]int, error) {
	unvisited := newSet()
	paths := make(map[int][]int)
	distances := make(map[int]int)
	paths[source] = make([]int, 1)
	paths[source][0] = source

	for k := range g.nodes {
		unvisited.add(k)
		distances[k] = -1;
	}
	distances[source] = 0;

	next_node := func() (int, error) {
		u := unvisited.asSlice();
		v := make([]int, 0)
		for _, ui := range u {
			if distances[ui] >= 0 {
				v = append(v, ui);
			}
		}

		if len(v) == 0 {
			return -1, errors.New("no nodes left")
		}

		f := func(l, r int) int {
			return distances[l] - distances[r]
		}
		return slices.MinFunc(v, f), nil
	}

	for len(unvisited) > 0 {
		current, err := next_node()
		if err != nil { break }
		unvisited.remove(current)

		for nbr := range g.nodes[current] {
			new_distance := len(paths[current]) + 1
			if (paths[nbr] == nil) || (len(paths[nbr]) > new_distance) {
				distances[nbr] = new_distance
				paths[nbr] = slices.Concat(paths[current], []int{nbr})
			}
		}

		if current == target { break }
	}

	if paths[target] != nil {
		return paths[target], nil
	} else {
		return nil, errors.New("no route to target!")
	}
}
