package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
)

const WAYPOINTS string = "roygbv";

func calc_dist(src int, dest int) int {
	var dist = dest - src;
	if (dist < 1) { dist += len(WAYPOINTS); }
	return dist;
}

func neg_dist(l, r int) int {
	return -calc_dist(l, r);
}

func main() {
	const n = len(WAYPOINTS);
	var wp_indices = make(map[rune]int);
	wps := make([]int, n);
	for i, w := range WAYPOINTS {
		ii := i + 1;
		wp_indices[w] = ii;
		wps[i] = ii;
	}
	r := bufio.NewReader(os.Stdin);

	var ranked_best_next_waypoints = make(map[int][]int);
	for _, wp := range wps {
		dests := slices.Clone(wps);
		slices.SortFunc(dests,
			func (wp_a, wp_b int) int {
				a := calc_dist(wp, wp_a);
				b := calc_dist(wp, wp_b);
				return b - a;
			},
		);
		ranked_best_next_waypoints[wp] = dests;
		fmt.Println(wp, dests);
	}

	// form histogram as we read the file
	var total = 0;
	var histogram = make(map[int]int);
	for {
		r, _, err := r.ReadRune()
		if (err != nil) { break } // finished reading input... I hope
		
		var i = wp_indices[r];
		if (i == 0) { continue; }

		histogram[i] ++;
		total ++;

		fmt.Printf("%c=%d, %d\n", r, i, total)
	}

	fmt.Println("--");

	var state = 1;
	var total_distance = 0;
	for range total {
		var next_i = 0;
		var next = ranked_best_next_waypoints[state][next_i];
		for (histogram[next] <= 0) && (next_i < (n-1)) {
			next_i ++;
			next = ranked_best_next_waypoints[state][next_i];
		}
		if (next_i >= n) { panic("ah!"); }
		histogram[next] --;

		fmt.Printf("%d, %d -> %d\n", calc_dist(state, next), state, next);

		total_distance += calc_dist(state, next);
		state = next;

	}

	fmt.Printf("%d\n", total_distance);

}
