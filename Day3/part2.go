package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
)

type RotatedSquareFinder struct {
	points map[Point]int;
}

func (s *RotatedSquareFinder) add_point(x, y int) {
	s.points[Point { x, y }] = len(s.points) + 1;
}

type IntegerEuclideanDistance struct {
	a, b int;
}

func makeEuc(dx, dy int) IntegerEuclideanDistance {
	var a = iAbs(dx)
	var b = iAbs(dy)

	if (a > b) {
		return IntegerEuclideanDistance { a, b };
	}
	return IntegerEuclideanDistance { b, a };
}

func (p Point) distanceTo(o Point) IntegerEuclideanDistance {
	return makeEuc(p.x - o.x, p.y - o.y);
}

type SquareKey struct {
	i, j, k, l int
}

func (p *Point) add(dx, dy int) Point {
	return Point { p.x + dx, p.y + dy }
}

func make_square_key(i, j, k, l int) SquareKey {
	ii := []int{ i, j, k, l };
	slices.Sort(ii);
	return SquareKey { ii[0], ii[1], ii[2], ii[3] };
}

type Vec2 struct {
	dx, dy int
}

func (s RotatedSquareFinder) find_squares() int {
	var squares map[SquareKey]bool = make(map[SquareKey]bool);
	for p1, i := range s.points {
		for p2, j := range s.points {
			if (p1 == p2) { continue; }
			var dx = p2.x - p1.x;
			var dy = p2.y - p1.y;

			p3 := p2.add(dy, -dx);
			k := s.points[p3];
			if (k == 0) { continue; }

			p4 := p3.add(-dx, -dy);
			l := s.points[p4];
			if (l == 0) { continue; }

			key := make_square_key(i, j, k, l)
			squares[key] = true;
		}
	}
	fmt.Println(squares);
	return len(squares);
}

func part2() {
	r := bufio.NewReader(os.Stdin);
	x, y := 0, 0;
	var square_finder = RotatedSquareFinder {
		make(map[Point]int),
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

	n_squares := square_finder.find_squares();
	fmt.Println("Part 2, num rotated squares =", n_squares);
}
