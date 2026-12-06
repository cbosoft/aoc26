package main

import (
	"fmt"
	"os"
	"strconv"
)

func usage(messages ...string) int {
	fmt.Println("Usage: ./aoc26_day6 {1, 2}");
	for _, message := range messages {
		fmt.Println(message)
	}
	return 1;
}

func main() {
	if (len(os.Args) < 2) {
		usage();
		return;
	}

	i, err := strconv.Atoi(os.Args[1]);
	if (err != nil) {
		usage("part specifier must be an integer")
		return;
	}

	switch (i) {
	case 1:
		part1();
		return;
	case 2:
		// part2();
		return;
	}

	usage(fmt.Sprintf("unknown part #%d", i));
}
