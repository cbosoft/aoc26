package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func part2() {
	r := bufio.NewReader(os.Stdin);
	var barcode_builder strings.Builder
	for {
		line, err := r.ReadString('\n');
		if (err != nil) { break }
		line = strings.TrimSpace(line)
		_, err = barcode_builder.WriteString(line)
		if (err != nil) { panic("!") }
	}
	barcode := barcode_builder.String()
	instruction := get_instruction(barcode)

	fmt.Println("instruction len", len(instruction))
}
