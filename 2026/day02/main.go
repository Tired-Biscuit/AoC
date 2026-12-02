package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed sample.txt
var sampleFile string

//go:embed input.txt
var inputFile string

func indexof(val rune, str []rune) int {
	for i, v := range str {
		if v == val {
			return i
		}
	}
	return -1
}

var code = []rune{'r', 'o', 'y', 'g', 'b', 'v'}

func atob(a rune, b rune) int {
	i := indexof(a, code)
	j := indexof(b, code)
	if (j+6-i)%6 == 0 {
		return 6
	}
	return (j + 6 - i) % 6
}

func part1(data string) int {
	input := strings.TrimSuffix(data, "\n")

	result, distance, prev := 0, 0, 'r'

	for _, char := range input {
		distance = atob(prev, char)
		if distance == 0 {
			result += 6
		}
		prev = char
		result += distance
	}

	return result
}

func part1static(data string) int {
	input := strings.TrimSuffix(data, "\n")

	result, distance, prev := 0, 0, 'r'

	for _, char := range input {
		distance = staticdistance(prev, char)
		if distance == 0 {
			result += 6
		}
		prev = char
		result += distance
	}

	return result
}

func part2(data string) int {
	input := strings.TrimSuffix(data, "\n")

	count := make(map[rune]int)
	for _, char := range input {
		count[char]++
	}

	result, prev := 0, 'r'
	finish := false
	for i := 0; i != 0 || finish != true; i = (i - 1 + 6) % 6 {
		if count[code[i]] > 0 {
			result += atob(prev, code[i]) + (count[code[i]]-1)*6
			prev = code[i]
		}
		if i > 0 {
			finish = true
		}
	}
	return result
}

func part2static(data string) int {
	input := strings.TrimSuffix(data, "\n")

	count := make(map[rune]int)
	for _, char := range input {
		count[char]++
	}

	result, prev := 0, 'r'
	finish := false
	for i := 0; i != 0 || finish != true; i = (i - 1 + 6) % 6 {
		if count[code[i]] > 0 {
			result += staticdistance(prev, code[i]) + (count[code[i]]-1)*6
			prev = code[i]
		}
		if i > 0 {
			finish = true
		}
	}
	return result
}

var file = inputFile

// var file = sampleFile

func staticdistance(from, to rune) int {
	switch [2]rune{from, to} {
	case [2]rune{'r', 'r'}:
		return 6
	case [2]rune{'r', 'o'}:
		return 1
	case [2]rune{'r', 'y'}:
		return 2
	case [2]rune{'r', 'g'}:
		return 3
	case [2]rune{'r', 'b'}:
		return 4
	case [2]rune{'r', 'v'}:
		return 5

	case [2]rune{'o', 'r'}:
		return 5
	case [2]rune{'o', 'o'}:
		return 6
	case [2]rune{'o', 'y'}:
		return 1
	case [2]rune{'o', 'g'}:
		return 2
	case [2]rune{'o', 'b'}:
		return 3
	case [2]rune{'o', 'v'}:
		return 4

	case [2]rune{'y', 'r'}:
		return 4
	case [2]rune{'y', 'o'}:
		return 5
	case [2]rune{'y', 'y'}:
		return 6
	case [2]rune{'y', 'g'}:
		return 1
	case [2]rune{'y', 'b'}:
		return 2
	case [2]rune{'y', 'v'}:
		return 3

	case [2]rune{'g', 'r'}:
		return 3
	case [2]rune{'g', 'o'}:
		return 4
	case [2]rune{'g', 'y'}:
		return 5
	case [2]rune{'g', 'g'}:
		return 6
	case [2]rune{'g', 'b'}:
		return 1
	case [2]rune{'g', 'v'}:
		return 2

	case [2]rune{'b', 'r'}:
		return 2
	case [2]rune{'b', 'o'}:
		return 3
	case [2]rune{'b', 'y'}:
		return 4
	case [2]rune{'b', 'g'}:
		return 5
	case [2]rune{'b', 'b'}:
		return 6
	case [2]rune{'b', 'v'}:
		return 1

	case [2]rune{'v', 'r'}:
		return 1
	case [2]rune{'v', 'o'}:
		return 2
	case [2]rune{'v', 'y'}:
		return 3
	case [2]rune{'v', 'g'}:
		return 4
	case [2]rune{'v', 'b'}:
		return 5
	case [2]rune{'v', 'v'}:
		return 6

	default:
		return 0
	}
}

func test1() int {
	return part1(file)
}

func test1static() int {
	return part1static(file)
}

func test2() int {
	return part2(file)
}

func test2static() int {
	return part2static(file)
}

func main() {
	fmt.Printf("Part 1: %d\n", part1(file))
	fmt.Printf("Part 2: %d\n", part2(file))
}
