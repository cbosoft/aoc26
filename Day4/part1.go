package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
)


func combine(barcode []rune, period int) ([]rune, error) {
	rv := make([]rune, period)

	b := len(barcode)
	r := b / period;
	if r*period < b { r ++ }

	// fmt.Printf("[p=%d] r=%d %s\n", period, r, string(barcode))

	for i := range period {
		//fmt.Printf("i=%d\n", i)
		rv[i] = '?'
		for j := range r {
			k := i + period*j
			if k >= b {
				continue
			}

			if (barcode[k] != rv[i]) && rv[i] != '?' && barcode[k] != '?' {
				//fmt.Printf("collision! b:%c i:%c\n", barcode[k], rv[i])
				//fmt.Printf("[p=%d] i=%d;j=%d;k=%d :: collision\n", period, i, j, k)
				return rv, errors.New("collision")
			}

			//fmt.Printf("[p=%d] i=%d;j=%d;k=%d :: %s\n", period, i, j, k, string(rv))
			
			if barcode[k] != '?' {
				rv[i] = barcode[k]
			}
		}
	}
	

	return rv, nil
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
	brunes := []rune(barcode)
	for i := range len(barcode)-1 {
		period := i + 1
		instr, err := combine(brunes, period)
		if (err == nil) {
			return string(instr)
		}
	}

	return barcode;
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
