package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
)

func iAbs(i int) int {
	if (i < 0) {
		return -i;
	}
	
	return i;
}

type Point struct {
	x, y int
}

type Square struct {
	tl, tr, bl, br Point;
}

type SquareFinder struct {
	points_by_x map[int][]int;
	points_by_y map[int][]int;
}

func (s SquareFinder) add_point(x, y int) {
	s.points_by_x[x] = append(s.points_by_x[x], y);
	s.points_by_y[y] = append(s.points_by_y[y], x);
}

func (s SquareFinder) find_squares() []Square {
	var squares map[Square]bool = make(map[Square]bool);
	for x1, y_points := range s.points_by_x {
		for _, y1 := range y_points {
			for _, x2 := range s.points_by_y[y1] {
				var w = x2 - x1;
				if (w <= 0) { continue; }

				for _, y2 := range s.points_by_x[x2] {
					var h = y2 - y1;
					if (h != w) { continue; }

					if (!slices.ContainsFunc(s.points_by_y[y2], func(px int) bool { return px == x1; })) {
						continue;
					}

					square := Square { Point { x1, y2 }, Point { x2, y2 }, Point { x1, y1 }, Point { x2, y2 } };
					squares[square] = true;
				}
			}
		}
	}
	var square_list []Square = make([]Square, len(squares));
	var i = 0;
	for s := range squares {
		square_list[i] = s;
		i ++;
	}
	return square_list;
}

func part1() {
	r := bufio.NewReader(os.Stdin);
	x, y := 0, 0;
	var square_finder = SquareFinder {
		make(map[int][]int),
		make(map[int][]int),
	};
	for {
		c, _, err := r.ReadRune();
		if (err != nil) { break } // finished reading input... I hope
		
		switch c {
		case '\n':
			x = 0; y++;
			continue;
		case '#':
			square_finder.add_point(x, y);
		}

		x++;
	}

	squares := square_finder.find_squares();
	fmt.Println("Part 1, num squares =", len(squares));
}
