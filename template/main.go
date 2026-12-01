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
	return 0
}

func part2() int {
	return 0
}

func main() {
	fmt.Println("Part 1:")
	r1 := part1()
	fmt.Println(r1)
	fmt.Println("Part 2:")
	r2 := part2()
	fmt.Println(r2)
}
