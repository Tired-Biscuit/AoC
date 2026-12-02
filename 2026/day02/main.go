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

func part1_old(data string) int {
	input := strings.TrimSuffix(data, "\n")

	result, distance, index := 0, 0, 0
	// val := '0'
	for _, char := range input {
		distance = 0
		for char != code[index] {
			index++
			distance++
			if index >= 6 {
				index = 0
			}
			// fmt.Println(string(char), string(code[distance]), distance, distance-indexof(lastval, code))
		}
		if distance == 0 {
			result += 6
		}
		result += distance

		// fmt.Println(string(lastval), string(val), distance, result, string(char))
		// lastval = val
	}

	return result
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

func part2_old(data string) int {
	input := strings.TrimSuffix(data, "\n")

	count := make(map[rune]int)
	for _, char := range input {
		count[char]++
	}

	result, finished, max := 0, 0, 0
	current := 'r'

	for finished == 0 {
		max = 0
		maxk := '0'
		for k, v := range count {
			if v > 0 {
				distance := atob(current, k)
				if distance == 0 {
					distance = 6
					// fmt.Println(string(current), string(k))
				}
				if distance >= max {
					max = distance
					maxk = k
				}

			}
		}
		if maxk != '0' {
			result += max
			result += (count[maxk] - 1) * 6
			count[maxk] = 0
			current = maxk
		} else {
			finished = 1
		}
	}

	return result
}

func exists(i int) int {
	if i > 0 {
		return 1
	}
	return 0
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
			fmt.Println(result, string(prev), string(code[i]), atob(prev, code[i]), count[code[i]], (count[code[i]]-1)*6)
			result += atob(prev, code[i]) + (count[code[i]]-1)*6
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

func main() {
	fmt.Printf("Part 1: %d\n", part1(file))
	fmt.Printf("Part 2: %d\n", part2(file))
}
