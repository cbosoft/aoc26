package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	// reading in from stdin
	r := bufio.NewReader(os.Stdin);

	// form histogram as we read the file
	histogram := make(map[int]int);
	for {
		line, err := r.ReadString('\n')
		if (err != nil) { break }

		line = strings.TrimSpace(line)
		n, err := strconv.Atoi(line);
		if (err != nil) { panic("ooh!") }

		// if n is not present, get returns 0 so this is safe.
		histogram[n]++;
		// sidenote: what a horrible default!
	}

	// extract keys (IDs) from histogram
	var ns []int
	for k := range histogram {
		ns = append(ns, k);
	}

	// ASCENDING sort IDs in place this time
	asc := func(i, j int) int { return histogram[i] - histogram[j]};
	slices.SortFunc(ns, asc);

	// BOTTOM 3 most frequent IDs
	bot0 := ns[0];
	bot1 := ns[1];
	bot2 := ns[2];

	// Multiply bottom three and there's your answer!
	fmt.Printf("%d x %d x %d = %d\n", bot0, bot1, bot2, bot0*bot1*bot2);
}
