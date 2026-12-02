package main

import (
	"fmt"
	"bufio"
	"os"
)

const WAYPOINTS string = "roygbv";

func main() {
	var wp_indices = make(map[rune]int);
	for i, w := range WAYPOINTS {
		wp_indices[w] = i+1;
	}
	r := bufio.NewReader(os.Stdin);
	const n = len(WAYPOINTS);

	// form histogram as we read the file
	var total_distance = 0;
	var state = 1;
	for {
		r, _, err := r.ReadRune()
		if (err != nil) { break } // finished reading input... I hope
		
		var i = wp_indices[r];
		if (i == 0) { continue; }

		var marginal_distance = i - state;
		if (marginal_distance < 1) { marginal_distance += n; } 

		total_distance += marginal_distance;
		state = i;
	}

	fmt.Printf("%d\n", total_distance);
}
