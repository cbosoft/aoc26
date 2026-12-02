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

	// Desc sort IDs in place
	desc := func(i, j int) int { return histogram[j] - histogram[i]};
	slices.SortFunc(ns, desc);

	// Top 3 most frequent IDs
	top0 := ns[0];
	top1 := ns[1];
	top2 := ns[2];

	// Multiply top two and there's your answer!
	fmt.Printf("%d x %d x %d = %d\n", top0, top1, top2, top0*top1*top2);
}
