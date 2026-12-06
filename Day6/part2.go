package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
)

type IVec2 struct {
	i, j int
}

func (pt IVec2) add(other IVec2) IVec2 {
	return IVec2 {
		pt.i + other.i,
		pt.j + other.j,
	}
}

func (pt IVec2) sub(other IVec2) IVec2 {
	return IVec2 {
		pt.i - other.i,
		pt.j - other.j,
	}
}

type RotMat struct {
	a, b, c, d int
}

func (r RotMat) apply(pt IVec2) IVec2 {
	var rv IVec2
	rv.i = pt.i * r.a + pt.j * r.b;
	rv.j = pt.i * r.c + pt.j * r.d;
	return rv
}

var Ident = RotMat {
	1, 0,
	0, 1,
}
var HFlip = RotMat {
	-1, 0,
	0, 1,
}
var VFlip = RotMat {
	1, 0,
	0, -1,
}
var Rot90 = RotMat {
	0, -1,
	1, 0,
}
var Rot180 = RotMat {
	-1, 0,
	0, -1,
}
var Rot270 = RotMat {
	0, 1,
	-1, 0,
}


func part2() {
	r := bufio.NewReader(os.Stdin)
	grid := newGrid()
	for {
		line, err := r.ReadString('\n')
		if (err != nil) { break }

		grid.build_line(strings.TrimSpace(line))
	}

	n_nodes := len(grid.nodes)
	side_length := int(math.Sqrt(float64(n_nodes)))

	corners := make([]int, 0)
	for node, nbrs := range grid.nodes {
		if len(nbrs) == 2 {
			corners = append(corners, node)
		}
	}

	sides := make([][]int, 0)
	for i, c := range corners {
		for j, d := range corners {
			if j >= i { break }
			p, err := grid.dijkstras(c, d)
			if (err == nil) && (len(p) == side_length) {
				sides = append(sides, p)
			}
		}
	}

	top := sides[0];
	left := sides[1];

	for i, t := range sides {
		done := false
		for j, l := range sides {
			if i == j { continue }
			if (t[0] == l[0]) {
				top = t
				left = l
				done = true
				break
			}
		}

		if done {
			break
		}
	}

	init := make([]int, side_length)
	for i := range side_length {
		init[i] = -1
	}

	compiled := make([][]int, side_length)
	for i := range side_length {
		compiled[i] = slices.Clone(init);
	}

	for i := range side_length {
		compiled[i][0] = top[i]
		compiled[0][i] = left[i]
	}

	if (top[0] != left[0]) { panic("starting point assumption is bad") }

	for i := 1; i < side_length; i++ {
		for j := 1; j < side_length; j++ {
			above := compiled[i-1][j]
			neighbours := grid.nodes[above]
			neighbours.remove(compiled[i-1][j-1])
			if j < (side_length - 1) {
				neighbours.remove(compiled[i-1][j+1])
			}
			if i > 1 {
				neighbours.remove(compiled[i-2][j])
			}
			if len(neighbours) != 1 {
				fmt.Println(compiled)
				fmt.Println(i, j, neighbours)
				panic("oh god too many neighbours, run away")
			}
			compiled[i][j] = neighbours.asSlice()[0]
		}
	}


	positions := make(map[int]IVec2)
	for i := range side_length {
		for j := range side_length {
			positions[compiled[i][j]] = IVec2 { i, j };
		}
	}


	var pos1, pos2, pos3 IVec2
	if side_length == 3 {
		pos1 = IVec2{11, 20}
		pos2 = IVec2{10, 22}
		pos3 = IVec2{12, 20}
	} else {
		pos1 = IVec2{47, 30}
		pos2 = IVec2{29, 59}
		pos3 = IVec2{56, 35}
	}

	flips := []RotMat {
		Ident, HFlip, VFlip,
	}
	rots := []RotMat {
		Ident, Rot90, Rot180, Rot270,
	}

	d12 := pos1.sub(pos2)
	d13 := pos1.sub(pos3)

	pt1 := positions[1]
	pt2 := positions[2]
	pt3 := positions[3]

	var offset IVec2;
	var flip RotMat;
	var rot RotMat;
	for _, f := range flips {
		f1 := f.apply(pt1)
		f2 := f.apply(pt2)
		f3 := f.apply(pt3)
		for _, r := range rots {
			r1 := r.apply(f1)
			r2 := r.apply(f2)
			r3 := r.apply(f3)

			dd12 := r1.sub(r2)
			dd13 := r1.sub(r3)

			fmt.Println(d12, d13, dd12, dd13)

			if (dd12.i == d12.i) && (dd12.j == d12.j) && (dd13.i == d13.i) && (dd13.j == d13.j) {
				fmt.Println("-->", pos1.sub(r1), pos2.sub(r2), pos3.sub(r3))
				offset = pos1.sub(r1)
				rot = r
				flip = f
			}
		}
	}

	fmt.Println(compiled)

	var poi IVec2
	if side_length == 3 {
		poi = positions[7]
	} else {
		poi = positions[2026]
	}

	poi_flipped := flip.apply(poi)
	poi_rotated := rot.apply(poi_flipped)

	poi_offset := poi_rotated.add(offset)

	fmt.Println(poi_offset)
	
}
