package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func rec_apply_ops(store *map[int]bool, ops []Operation, state string) {
	for _, op := range ops {
		next := op(state)
		if len(next) >= 5 {
			continue
		}

		next_int, err := strconv.Atoi(next)
		if err != nil { panic("!") }

		if (*store)[next_int] {
			continue
		}

		(*store)[next_int] = true

		rec_apply_ops(store, ops, next)
	}
}


func get_set_possible_outputs_4_digits(ops []Operation) map[int]bool {
	rv := make(map[int]bool)

	rec_apply_ops(&rv, ops, "0")

	return rv
}

func part2() {
	r := bufio.NewReader(os.Stdin);
	var input_builder strings.Builder

	for {
		line, err := r.ReadString('\n');
		if (err != nil) { break }
		input_builder.WriteString(line)
	}

	input := input_builder.String()
	ops := parse_ops(input)
	possible_values := get_set_possible_outputs_4_digits(ops)

	sum := 0
	for v := range possible_values {
		sum += v
	}

	fmt.Println(sum)
}
