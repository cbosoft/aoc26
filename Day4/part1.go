package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
)


func combine(a_str, b_str string) ([]rune, error) {
	a := []rune(a_str)
	b := []rune(b_str)

	rv := make([]rune, len(a))
	for i := range a {
		ri := a[i]
		var rj rune
		if i >= len(b) {
			rj = '?'
		} else {
			rj = b[i]
		}

		if ri == '?' {
			rv[i] = rj
		} else if rj == '?' {
			rv[i] = ri
		} else if rj == ri {
			rv[i] = ri
		} else {
			// fmt.Println("collision", a_str, b_str, i)
			return rv, errors.New("collision!")
		}
	}

	return rv, nil
}

func shift(s []rune, n int) []rune {
	runes := make([]rune, len(s))

	for i, r := range s {
		j := (i + n) % len(s)
		runes[j] = r
	}

	return runes
}


func simplify(instruction, barcode string) string {
	n := len(instruction)
	rv := instruction
	for i := range instruction[:n - 1] {
		left := instruction[:i+1]
		right := instruction[i+1:n]
		// fmt.Printf("pivoting [%s \\ %s]", left, right);

		proposal, err := combine(left, right)
		if err != nil {
			// fmt.Print(" collided!\n")
			continue
		}

		//for range len(proposal) {
		  fmt.Printf(" -> %s", string(proposal))
			if check(proposal, barcode) {
				// this proposal works, can it be simplified?
				proposal = []rune(simplify(string(proposal), barcode))

				if len(proposal) < len(rv) {
					rv = string(proposal);
					fmt.Print(" accepted!")
				} else {
					fmt.Printf(" -> longer than prior solution %s", rv)
				}
			} else {
				fmt.Printf(" -> not accepted for %s", barcode)
			}
			proposal = shift(proposal, 1)
		  fmt.Print("\n")
		//}
		
		// fmt.Print("\n")
	}
	// fmt.Print("\n")

	return rv
}


func check(instruction []rune, barcode string) bool {
	// fmt.Println(string(instruction), "vs", barcode)
	if len(instruction) == 0 {
		return false;
	}

	for i, c := range barcode {
		j := i % len(instruction)

		if (instruction[j] != c) && (c != '?') {
			return false;
		}
	}

	return true;
}


func get_instruction(barcode string) string {
	barcode = strings.TrimSpace(barcode)
	dof := 0
	for _, r := range barcode {
		if r == '?' {
			dof ++
		}
	}

	var complex_instruction = barcode
	if len(complex_instruction) < 1 {
		complex_instruction = "?"
	}
	var instruction = complex_instruction
	var intermediate = complex_instruction
	for {
		instruction = simplify(intermediate, barcode)
		if instruction == intermediate {
			break;
		}
		intermediate = instruction
	}

	if !check([]rune(instruction), barcode) {
		panic("!")
	}

	improvement := len(complex_instruction) - len(instruction)

	if len(instruction) > 2 && improvement < 3 && dof > 2 {
		fmt.Printf("B=%s; C=%s (len=%d); I=%s (len=%d); impr %d; dof %d\n", barcode, complex_instruction, len(complex_instruction), instruction, len(instruction), improvement, dof)
	}

	return instruction;
}


func part1() {
	r := bufio.NewReader(os.Stdin);
	var n = 0
	for {
		line, err := r.ReadString('\n');
		if (err != nil) { break }

		instruction := get_instruction(line)

		n += len(instruction)
	}

	fmt.Println(n, "instructions")
}
