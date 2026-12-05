package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

type Operation func(string) string;

func op_mult(s string, a int) string {
	b, err := strconv.Atoi(s)
	if err != nil { panic("!") }
	return fmt.Sprintf("%d", b*a)
}

func op_div(s string, a int) string {
	b, err := strconv.Atoi(s)
	if err != nil { panic("!") }
	return fmt.Sprintf("%d", b/a)
}

func op_translate(s string, a, b rune) string {
	rs := []rune(s)
	for i := range len(rs) {
		if rs[i] == a {
			rs[i] = b;
		}
	}
	return string(rs)
}

func op_oct(s string) string {
	b, err := strconv.Atoi(s)
	if err != nil { panic("!") }
	return fmt.Sprintf("%o", b)
}

func op_bksp(s string) string {
	if len(s) > 1 {
		return s[:len(s)-1]
	}
	return "0"
}

func parse_ops(s string) []Operation {
	command_re, err := regexp.Compile(`\[(?:(\d+)|(\*\d+)|(/\d+)|(\d+->\d+)|(oct)|(bksp))\]`)
	if (err != nil) { panic(err.Error()) }

	rv := make([]Operation, 0);

	for _, op := range command_re.FindAllString(s, -1) {
		groups := command_re.FindStringSubmatch(op)
		switch {
		case len(groups[1]) > 0:
			rv = append(rv, func(s string) string { return strings.TrimLeft(fmt.Sprintf("%s%s", s, groups[1]), "0") });
		case len(groups[2]) > 0:
			i, err := strconv.Atoi(strings.TrimLeft(groups[2], "*"))
			if err != nil { panic("!") }
			rv = append(rv, func(s string) string { return op_mult(s, i) });
		case len(groups[3]) > 0:
			i, err := strconv.Atoi(strings.TrimLeft(groups[3], "/"))
			if err != nil { panic("!") }
			rv = append(rv, func(s string) string { return op_div(s, i) });
		case len(groups[4]) > 0:
			parts := []rune(groups[4])
			rv = append(rv, func(s string) string { return op_translate(s, parts[0], parts[3]) });
		case len(groups[5]) > 0:
			rv = append(rv, func(s string) string { return op_oct(s) });
		case len(groups[6]) > 0:
			rv = append(rv, func(s string) string { return op_bksp(s) });
		}
	}

	return rv;
}

func get_set_possible_outputs(ops []Operation) map[int]bool {
	rv := make(map[int]bool)
	
	start := "0"
	rv[0] = true

	for _, opi := range ops {
		vi := opi(start)
		vii, err := strconv.Atoi(vi)
		if err != nil { panic("!") }
		rv[vii] = true
		for _, opj := range ops {
			vij := opj(vi)
			viji, err := strconv.Atoi(vij)
			if err != nil { panic("!") }
			rv[viji] = true
			for _, opk := range ops {
				vijk := opk(vij)
				vijki, err := strconv.Atoi(vijk)
				if err != nil { panic("!") }
				rv[vijki] = true
			}
		}
	}

	return rv
}


func part1() {
	r := bufio.NewReader(os.Stdin);
	var input_builder strings.Builder

	for {
		line, err := r.ReadString('\n');
		if (err != nil) { break }
		input_builder.WriteString(line)
	}

	input := input_builder.String()
	ops := parse_ops(input)
	possible_values := get_set_possible_outputs(ops)

	sum := 0
	for v := range possible_values {
		sum += v
	}

	fmt.Println(sum)
}
