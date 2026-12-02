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

func toi(s string) int {
	i, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	} else {
		return i
	}
}

func part1() int {
	input := strings.TrimSuffix(file, "\n")

	lines := strings.Split(input, "\n")

	counter := make(map[string]int)

	for _, line := range lines {
		strings.TrimSuffix(line, "\n")
		counter[line]++
	}

	r1, r2, r3 := "", "", ""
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

	return toi(r1) * toi(r2) * toi(r3)
}

func part2() int {
	input := strings.TrimSuffix(file, "\n")

	lines := strings.Split(input, "\n")

	counter := make(map[string]int)

	for _, line := range lines {
		strings.TrimSuffix(line, "\n")
		counter[line]++
	}

	r1, r2, r3 := "", "", ""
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

	return toi(r1) * toi(r2) * toi(r3)
}

var file = inputFile

func main() {
	fmt.Printf("Part 1: %d\n", part1())
	fmt.Printf("Part 2: %d\n", part2())
}
