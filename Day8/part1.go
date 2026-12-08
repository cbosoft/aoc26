package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type PasswordSpec struct {
	seed string
	start, length int
}

func ParseInput() PasswordSpec {
	r := bufio.NewReader(os.Stdin)
	
	line, err := r.ReadString('\n')
	line = strings.TrimSpace(line)
	if err != nil { panic(err.Error()) }
	seed := strings.Split(line, ": ")[1]

	line, err = r.ReadString('\n')
	line = strings.TrimSpace(line)
	if err != nil { panic(err.Error()) }
	start, err := strconv.Atoi(strings.Split(line, ": ")[1])
	if err != nil { panic(err.Error()) }

	line, err = r.ReadString('\n')
	line = strings.TrimSpace(line)
	if err != nil { panic(err.Error()) }
	length, err := strconv.Atoi(strings.Split(line, ": ")[1])
	if err != nil { panic(err.Error()) }

	return PasswordSpec { seed, start, length }
}


func part1() {
	pw_spec := ParseInput()
	pw_spec.start += 10000;

	data := pw_spec.seed
	i := 1
	for len(data) < (pw_spec.start + pw_spec.length - 1) {
		var sb strings.Builder
		sb.WriteString(data)
		substr := []rune(data[i-1:i+i-1])
		slices.Reverse(substr)
		sb.WriteString(string(substr))
		data = sb.String()
		i++
	}

	fmt.Println("Password:", data[pw_spec.start-1:pw_spec.start+pw_spec.length-1])
}
