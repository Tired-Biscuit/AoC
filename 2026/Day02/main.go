package main

import (
	"cmp"
	_ "embed"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

//go:embed sample.txt
var sampleFile string

//go:embed input.txt
var inputFile string

var input = strings.TrimSuffix(inputFile, "\n")

var lines = strings.Split(input, "\n")

// var instructions = strings.ReplaceAll(strings.TrimSuffix(strings.Split(inputFile, "\n\n")[1], "\n"), "\n", "")

// var cols = len(lines[0])
// var rows = len(lines)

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
	input := strings.TrimSuffix(inputFile, "\n")

	lines := strings.Split(input, "\n")

	counter := make(map[int]int)
	for _, line := range lines {
		strings.TrimSuffix(line, "\n")
		counter[toi(line)]++
	}

	tosort := []Pos{}

	for key, value := range counter {
		tosort = append(tosort, Pos{key, value})
		// fmt.Printf("map %d %d\n", key, value)
	}

	slices.SortFunc(tosort, func(a, b Pos) int {
		return cmp.Compare(b.Y, a.Y)
	})

	// for _, value := range tosort {
	// 	fmt.Printf("map %d %d\n", value.X, value.Y)
	// }

	result := 1
	for _, value := range tosort[:3] {
		result = result * value.X
	}
	return result
}

func part2() int {
	input := strings.TrimSuffix(inputFile, "\n")

	lines := strings.Split(input, "\n")

	counter := make(map[int]int)
	for _, line := range lines {
		strings.TrimSuffix(line, "\n")
		counter[toi(line)]++
	}

	tosort := []Pos{}

	for key, value := range counter {
		tosort = append(tosort, Pos{key, value})
		// fmt.Printf("map %d %d\n", key, value)
	}

	slices.SortFunc(tosort, func(a, b Pos) int {
		return cmp.Compare(a.Y, b.Y)
	})

	// for _, value := range tosort {
	// 	fmt.Printf("map %d %d\n", value.X, value.Y)
	// }

	result := 1
	for _, value := range tosort[:3] {
		result = result * value.X
	}
	return result
}

func main() {
	fmt.Println("Part 1:")
	start := time.Now()
	r1 := part1()
	t1 := time.Now().Sub(start)
	fmt.Println(r1, t1)
	fmt.Println("Part 2:")
	start = time.Now()
	r2 := part2()
	t2 := time.Now().Sub(start)
	fmt.Println(r2, t2)
}
