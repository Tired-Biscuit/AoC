package main

import (
	_ "embed"
	"fmt"
	"math"
	"slices"
	"strings"
)

//go:embed sample.txt
var sampleFile string

//go:embed input.txt
var inputFile string

var colors = []rune{'r', 'o', 'y', 'g', 'b', 'v'}

func isRepeated(word, text []rune) bool {
	i, count := 0, 0
	for i < len(word) && i+len(word)*count < len(text) {
		// fmt.Println(string(word[i]), string(text[i+len(word)*count]), i+len(word)*count)
		if word[i] != text[i+len(word)*count] && text[i+len(word)*count] != '?' {
			return false
		}
		i++
		if i == len(word) {
			i = 0
			count++
		}
	}
	return true
}

func minimalPattern(text []rune) int {
	for d := 1; d <= len(text); d++ {
		word := text[:d]
		if isRepeated(word, text) {
			return d
		}
	}
	return 0
}

func deepSearch(input []rune) (int, []rune) {
	word := make([]rune, len(input))

	copy(word, input)

	if slices.Contains(word, '?') {
		min := len(word)
		bestWord := make([]rune, len(word))
		i := slices.Index(word, '?')
		for _, color := range colors {
			word[i] = color

			patternSize, result := deepSearch(word)
			if patternSize > 0 && patternSize < min {
				copy(bestWord, result)
				min = patternSize
			}
		}
		return min, bestWord
	}
	return minimalPattern(word), word
}

func part1(data string) int {
	input := strings.TrimSuffix(data, "\n")

	lines := strings.Split(input, "\n")

	result := 0
	for _, barcode := range lines {
		size, _ := deepSearch([]rune(barcode))
		// fmt.Println(size, string(res))
		result += size
	}

	return result
}

func part1fast(data string) int {
	input := strings.TrimSuffix(data, "\n")
	lines := strings.Split(input, "\n")

	sum := 0

	for _, barcode := range lines {
		result := float64(0)
		value := 0

		for length := len(barcode); length > 0; length-- {
			value = scanPart([]rune(barcode), length, length-1)
			if result == 0 {
				result = float64(value)
			} else if value != 0 {
				result = math.Min(float64(value), result)
			}
		}
		sum += int(result)
	}

	return sum
}

func scanDupe(text []rune, length int, i int) bool {
	k := 0
	j := i
	val := text[j]

	for j+k*length < len(text) {

		if text[j+k*length] != '?' && text[j+k*length] != val && val != '?' {
			return false
		} else if text[j+k*length] != '?' && val == '?' {
			val = text[j+k*length]
		}
		k++
	}
	return true
}

func scanPart(text []rune, startLength int, minLength int) int {
	length := startLength
	i := 0
	for length > minLength {
		dupe := scanDupe(text, length, i)

		i++

		if dupe == false {
			i = 0
			length--
		}
		if i == length {
			if dupe {
				return length
			}
			i = 0
			length--
		}
	}
	return 0
}

func part2(data string) int {
	input := strings.TrimSuffix(data, "\n")
	barcode := []rune(strings.ReplaceAll(input, "\n", ""))

	value := 0
	result := float64(0)
	for divisor := 2; divisor <= 10; divisor++ {
		value = scanPart(barcode, len(barcode)/divisor, len(barcode)/(divisor+1))
		if result == 0 {
			result = float64(value)
		} else if value != 0 {
			result = math.Min(float64(value), result)
		}
	}

	return int(result)
}

var file = inputFile

// var file = sampleFile

func main() {
	// fmt.Println("Part 1:", part1(file))
	fmt.Println("Part 1 Fast:", part1fast(file))
	fmt.Println("Part 2:", part2(file))
}
