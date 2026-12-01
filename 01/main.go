package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
)

//go:embed sample.txt
var sampleFile string

//go:embed input.txt
var inputFile string

var input = strings.TrimSuffix(inputFile, "\n")

var lines = strings.Split(input, "\n")

func toi(s string) int {
	i, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	} else {
		return i
	}
}

func abs(i int) int {
	if i > 0 {
		return i
	} else {
		return -i
	}
}

type Vect struct{ X, Y int }
type Pos Vect

func (p Pos) add(v Vect) Pos {
	p.X += v.X
	p.Y += v.Y
	return p
}

var N = Vect{0, -1}
var E = Vect{1, 0}
var S = Vect{0, 1}
var W = Vect{-1, 0}

var CARDINALS = []Vect{N, E, S, W}

func getVectorFromInstruction(instruction rune) Vect {
	var vector Vect
	switch instruction {
	case '^':
		vector = N
	case '>':
		vector = E
	case 'v':
		vector = S
	case '<':
		vector = W
	}
	return vector
}

func (pos Pos) move(vector Vect, links map[Pos]Pos, walls map[Pos]struct{}) {
}

func part1() int {
	input := strings.TrimSuffix(file, "\n")

	lines := strings.Split(input, "\n")

	counter := make(map[int]int)

	for _, line := range lines {
		strings.TrimSuffix(line, "\n")
		counter[toi(line)]++
	}

	r1, r2, r3 := 0, 0, 0
	v1, v2, v3 := 0, 0, 0
	for key, value := range counter {
		if v1 <= value {
			r3, v3 = r2, v2
			r2, v2 = r1, v1
			r1, v1 = key, value
		} else if v2 <= value {
			r3, v3 = r2, v2
			r2, v2 = key, value
		} else if v3 <= value {
			r3, v3 = key, value
		}
	}

	return r1 * r2 * r3
}

func part2() int {
	input := strings.TrimSuffix(file, "\n")

	lines := strings.Split(input, "\n")

	counter := make(map[int]int)

	for _, line := range lines {
		strings.TrimSuffix(line, "\n")
		counter[toi(line)]++
	}

	// vals := slices.Collect(maps.Values(counter))

	r1, r2, r3 := 0, 0, 0
	v1, v2, v3 := 999999999999999999, 999999999999999999, 999999999999999999
	for key, value := range counter {
		if v1 >= value {
			r3, v3 = r2, v2
			r2, v2 = r1, v1
			r1, v1 = key, value
		} else if v2 >= value {
			r3, v3 = r2, v2
			r2, v2 = key, value
		} else if v3 >= value {
			r3, v3 = key, value
		}
	}

	return r1 * r2 * r3
}

var file = inputFile

func main() {
	fmt.Println("Part 1:")
	r1 := part1()
	fmt.Println(r1)
	fmt.Println("Part 2:")
	r2 := part2()
	fmt.Println(r2)
}
