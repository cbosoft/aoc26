package main

import (
	"bufio"
	"os"
	"strings"
	"testing"
)


func Test_combine1(t *testing.T) {
	left := "a?c"
	right := "?b?"
	c, err := combine(left, right)
	if err != nil {
		t.Error("unexpected error")
	}

	cstr := string(c)
	if cstr != "abc" {
		t.Error("bad combined value; expected abc, got", cstr)
	}
}


func Test_combine2(t *testing.T) {
	left := "a?c"
	right := "cb?"
	_, err := combine(left, right)
	if err == nil {
		t.Error("unexpected LACK of error")
	}
}


func Test_simplify1(t *testing.T) {
	complex_instruction := "abcabc"
	instruction := simplify(complex_instruction, complex_instruction)

	if instruction != "abc" {
		t.Error("bad simplified instruction; expected abc, got", instruction)
	}
}

func Test_simplify2(t *testing.T) {
	complex_instruction := "rgbrgbrgbr"
	instruction := simplify(complex_instruction, complex_instruction)

	if instruction != "rgb" {
		t.Error("bad simplified instruction; expected rgb, got", instruction)
	}
}

func Test_simplify3(t *testing.T) {
	complex_instruction := "b??o?b"
	correct := "bb?o"
	instruction := simplify(complex_instruction, complex_instruction)

	if instruction != correct {
		t.Error("bad simplified instruction; expected", correct, "got", instruction)
	}
}

func Test_run(t *testing.T) {
	input := []string {
		"rgbrgbrgbr",
		"?rv",
		"o??v???y",
		"??bg?v??",
		"??b?????",
		"???",
	};

	var n = 0;
	for _, barcode := range input {
		instruction := get_instruction(barcode);
		n += len(instruction);
	}

	if n != 16 {
		t.Error("bad test result; expected 16, got", n)
	}
}


func Test_custom_input(t *testing.T) {
	f, err := os.Open("test_data.txt")
	if err != nil { t.Error("could not open test data") }

	r := bufio.NewReader(f)
	var n_fails = 0
	for {
		line, err := r.ReadString('\n');
		if (err != nil) { break }

		line = strings.TrimSpace(line);

		parts := strings.SplitN(line, ",", 2)

		barcode := parts[0];
		correct_instruction := parts[1];

		instruction := get_instruction(barcode)

		if instruction != correct_instruction {
			n_fails ++
			t.Logf("Bad instruction for %s. Got %s, expected %s.", barcode, instruction, correct_instruction)
		}
	}

	if n_fails > 0 {
		t.Fail();
	}
}

