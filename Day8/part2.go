package main

import (
	"fmt"
)

func isqrt(n int) int {
	// newton's method
	// can't use built-in math.Sqrt as it's float only
	if n < 2 {
		return n
	}
	x := n/2 + 1
	y := (x + n/x) / 2
	for y < x {
		x = y
		y = (x + n/x) / 2
	}
	return x
}

func get_triangular_degree(tri_num int) int {
	return (2*isqrt(8*tri_num + 1) - 1)/4;
}

func get_triangular_number(tri_deg int) int {
	return ((tri_deg + 1)*tri_deg)/2
}

func get_character(seed []rune, position int) rune {
	offset := len(seed)

	for position >= offset {
		segment_width := get_triangular_degree(position - offset) + 1
		segment_start := offset + get_triangular_number(segment_width - 1) - 1

		// index of this position, within the segment
		segment_index := position - segment_start

		// where did this segment come from?
		source_start := segment_width - 1
		position = source_start + segment_width - segment_index
	}

	return seed[position]
}


func part2() {
	pw_spec := ParseInput()
	pw_spec.start += 100000000000000 // gulp

	// can't brute force this without stealing all of Sam Altman's RAM
	// start from the end and work back until you get to the seed, for each letter in the password

	pw := make([]rune, pw_spec.length);
	for i := range pw_spec.length {
		pw[i] = get_character([]rune(pw_spec.seed), pw_spec.start + i - 1)
	}
	
	fmt.Println("Password:", string(pw))
}
