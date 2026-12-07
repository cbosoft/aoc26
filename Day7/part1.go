package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
)

type Coordinate struct {
	x, y int
}

func (c *Coordinate) Add(other Coordinate) Coordinate {
	return Coordinate {
		c.x + other.x,
		c.y + other.y,
	}
}

func (c *Coordinate) Midpoint(other Coordinate) Coordinate {
	return Coordinate {
		(c.x + other.x)/2,
		(c.y + other.y)/2,
	}
}


func (c *Coordinate) Repr() string {
	return fmt.Sprintf("%d,%d", c.x, c.y)
}

type Instruction interface {
	Apply(map[string]Coordinate) error
	Dependencies() []string
}

type BaseCoordDefinition struct {
	target string
}

type AbsoluteCoordDefinition struct {
	BaseCoordDefinition
	value Coordinate
}

func (a *AbsoluteCoordDefinition) Apply(data map[string]Coordinate) error {
	data[a.target] = a.value
	return nil
}

func (a *AbsoluteCoordDefinition) Dependencies() []string {
	return make([]string, 0)
}

type RelativeCoordDefinition struct {
	BaseCoordDefinition
	relative_to string
	delta Coordinate
}

func (r *RelativeCoordDefinition) Apply(data map[string]Coordinate) error {
	val, ok := data[r.relative_to]
	if !ok {
		return errors.New("missing dep!")
	}

	data[r.target] = val.Add(r.delta)

	return nil
}

func (r *RelativeCoordDefinition) Dependencies() []string {
	return []string { r.relative_to }
}

type BetweenCoordDefinition struct {
	BaseCoordDefinition
	a, b string
}

func (b *BetweenCoordDefinition) Apply(data map[string]Coordinate) error {
	a_coord, ok := data[b.a]
	if !ok {
		return errors.New("missing dep!")
	}
	b_coord, ok := data[b.b]
	if !ok {
		return errors.New("missing dep!")
	}

	data[b.target] = a_coord.Midpoint(b_coord)

	return nil
}

func (b *BetweenCoordDefinition) Dependencies() []string {
	return []string { b.a, b.b }
}

type Instructions map[string]Instruction

func ParseInstructions() Instructions {
	r := bufio.NewReader(os.Stdin)
	absolute_def_re, err := regexp.Compile(`(\w+) is at (\d+),(\d+)`)
	if err != nil { panic(err.Error()) }
	relative_def_re, err := regexp.Compile(`(\w+) is ([+-]\d+),([+-]\d+) from (\w+)`)
	if err != nil { panic(err.Error()) }
	between_def_re, err := regexp.Compile(`(\w+) is between (\w+) and (\w+)`)
	if err != nil { panic(err.Error()) }

	instructions := make(map[string]Instruction)
	for {
		line, err := r.ReadString('\n')
		if (err != nil) { break }

		if sm := absolute_def_re.FindStringSubmatch(line); sm != nil {
			target := sm[1]
			x, err := strconv.Atoi(sm[2])
			if err != nil { panic(err.Error()) }
			y, err := strconv.Atoi(sm[3])
			if err != nil { panic(err.Error()) }
			instr := new(AbsoluteCoordDefinition {
				BaseCoordDefinition { target },
				Coordinate { x, y },
			})
			instructions[target] = instr
		} else if sm := relative_def_re.FindStringSubmatch(line); sm != nil {
			target := sm[1]
			x, err := strconv.Atoi(sm[2])
			if err != nil { panic(err.Error()) }
			y, err := strconv.Atoi(sm[3])
			if err != nil { panic(err.Error()) }
			relative_to := sm[4]
			instr := new(RelativeCoordDefinition {
				BaseCoordDefinition { target },
				relative_to,
				Coordinate { x, y },
			})
			instructions[target] = instr
		} else if sm := between_def_re.FindStringSubmatch(line); sm != nil {
			target := sm[1]
			a := sm[2]
			b := sm[3]
			instr := new(BetweenCoordDefinition {
				BaseCoordDefinition { target },
				a, b,
			})
			instructions[target] = instr
		}
	}

	return instructions
}


func (instructions Instructions) ResolveCoordinate(target string) Coordinate {
	data := make(map[string]Coordinate)
	unmet_dependencies := []string { target }
	to_resolve := []string { target }
	for len(to_resolve) > 0 {
		tgt := to_resolve[0]
		to_resolve = to_resolve[1:]

		i, found := instructions[tgt]
		if !found {
			panic(fmt.Sprintf("%s instruction not found!", tgt))
		}

		for _, dep := range i.Dependencies() {
			to_resolve = append(to_resolve, dep)
			unmet_dependencies = append(unmet_dependencies, dep)
		}
	}

	unmet := func(s string) int {
		i := instructions[s]
		n_unmet := 0
		for _, dep := range i.Dependencies() {
			_, ok := data[dep]
			if !ok { n_unmet ++ }
		}
		return n_unmet
	}

	for len(unmet_dependencies) > 0 {
		slices.SortFunc(unmet_dependencies, func(a, b string) int { return unmet(a) - unmet(b) })
		dep := unmet_dependencies[0]
		unmet_dependencies = unmet_dependencies[1:]

		i:= instructions[dep]
		i.Apply(data)
	}

	loc, ok := data[target]
	if !ok {
		panic("oh no target not found")
	}

	return loc
}

func part1() {
	instructions := ParseInstructions()
	coord := instructions.ResolveCoordinate("SHOVEL")
	fmt.Println(coord.Repr())
}
