package main

import (
	_ "embed"
	"fmt"
	"math"
	"slices"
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

func executeOp(op string, value int) int {
	result := value
	if strings.Contains(op, "-") {
		newresult, i := 0, 0
		mult := 1
		for result >= 10 {
			if result%(10) == toi(string(op[0])) {
				newresult += toi(string(op[len(op)-1])) * mult
			} else {
				newresult += result % (10) * mult
			}

			result = result / 10
			i++
			mult = int(math.Pow(10, float64(i)))
		}
		if result%(10) == toi(string(op[0])) {
			newresult += toi(string(op[len(op)-1])) * mult
		} else {
			newresult += result % (10) * mult
		}
		return newresult
	} else if strings.Contains(op, "*") {
		return value * toi(op[1:])
	} else if strings.Contains(op, "/") {
		return value / toi(op[1:])
	} else if strings.Contains(op, "b") {
		return value / 10
	} else if strings.Contains(op, "o") {
		return toi(fmt.Sprintf("%o", value))
	} else {
		return value*10 + toi(op)
	}
}

func calculateOp(ops []string, remaining int, value int) []int {
	if remaining > 0 {
		values := []int{}
		for i := range len(ops) {
			result := executeOp(ops[i][1:len(ops[i])-1], value)
			vals := calculateOp(ops, remaining-1, result)
			for _, val := range vals {
				if !slices.Contains(values, val) {
					values = append(values, val)
				}
			}
		}
		return values
	} else {
		return []int{value}
	}
}

func part1(data string) int {
	input := strings.TrimSuffix(data, "\n")

	operations := strings.Fields(input)

	result := 0
	values := calculateOp(operations, 3, 0)
	for _, value := range values {
		result += value
	}

	return result
}

func calculateOp2(ops []string, values *[]int, value int) **[]int {
	for i := range len(ops) {
		result := executeOp((ops[i][1 : len(ops[i])-1]), value)
		if result > 9999 {
			continue
		}
		if slices.Contains(*values, result) {
			continue
		}

		*values = append(*values, result)

		calculateOp2(ops, values, result)
	}
	return &values
}

func part2(data string) int {
	input := strings.TrimSuffix(data, "\n")

	operations := strings.Fields(input)

	result := 0
	values := make([]int, 200)
	calculateOp2(operations, &values, 0)
	for _, value := range values {
		result += value
	}

	return result
}

var file = inputFile

// var file = sampleFile

func main() {
	fmt.Println("Part 1:", part1(file))
	fmt.Println("Part 2:", part2(file))
}
