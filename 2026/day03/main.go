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

func (p Pos) String() string {
	return fmt.Sprintf("{%v %v}", p.X, p.Y)
}

func (pos Pos) move(vector Vect, links map[Pos]Pos, walls map[Pos]struct{}) {
}

func part1(data string) int {
	input := strings.TrimSuffix(data, "\n")
	lines := strings.Split(input, "\n")

	result := 0

	terrain := make(map[Pos]int)

	size := Vect{len(lines[0]), len(lines)}

	for row, line := range lines {
		for col, tree := range line {
			if tree == '#' {
				terrain[Pos{col, row}] = 1
			}
		}
	}

	for pos, tree := range terrain {
		if tree == 1 {

			for d := 1; pos.X+d < size.X && pos.Y+d < size.Y; d++ {
				topRight := Pos{pos.X + d, pos.Y}
				bottomLeft := Pos{pos.X, pos.Y + d}
				bottomRight := Pos{pos.X + d, pos.Y + d}

				if terrain[topRight] == 1 && terrain[bottomLeft] == 1 && terrain[bottomRight] == 1 {
					result++
				}
			}
		}
	}

	return result
}

func part1fast(data string) int {
	input := strings.TrimSuffix(data, "\n")
	lines := strings.Split(input, "\n")

	result := 0

	size := Vect{len(lines[0]), len(lines)}

	for posY, line := range lines {
		for posX, tree := range line {

			if tree == '#' {

				for d := 1; posX+d < size.X && posY+d < size.Y; d++ {

					if lines[posY][posX+d] == '#' && lines[posY+d][posX] == '#' && lines[posY+d][posX+d] == '#' {
						result++
					}
				}
			}

		}
	}

	return result
}

func part2(data string) int {
	input := strings.TrimSuffix(data, "\n")
	lines := strings.Split(input, "\n")

	result := 0

	terrain := make(map[Pos]int)

	size := Vect{len(lines[0]), len(lines)}

	validX := make(map[int][]int)

	for row, line := range lines {
		for col, tree := range line {
			if tree == '#' {
				terrain[Pos{col, row}] = 1
				validX[row] = append(validX[row], col)
			}
		}
	}

	for pos, tree := range terrain {
		if tree == 1 {

			for row := pos.Y; row < size.Y; row++ {
				for _, col := range validX[row] {
					if col > pos.X {
						d := col - pos.X
						bias := row - pos.Y

						topRight := Pos{col, row}
						bottomLeft := Pos{pos.X - bias, pos.Y + d}
						bottomRight := Pos{pos.X + d - bias, pos.Y + d + bias}

						if terrain[topRight] == 1 && terrain[bottomLeft] == 1 && terrain[bottomRight] == 1 {
							result++
						}
					}
				}

			}
		}
	}

	return result
}

func part2fast(data string) int {
	input := strings.TrimSuffix(data, "\n")
	lines := strings.Split(input, "\n")

	result := 0

	// terrain := make(map[Pos]int)

	size := Vect{len(lines[0]), len(lines)}

	// validX := make(map[int][]int)

	for posY, line := range lines {
		for posX, tree := range line {
			if tree == '#' {

				for row := posY; row < size.Y; row++ {
					for col := posX; col < size.X; col++ {
						if col > posX && lines[row][col] == '#' {
							d := col - posX
							bias := row - posY

							if 0 <= posX-bias && 0 <= posX+d-bias && posX+d-bias < size.X && posY+d < size.Y && posY+d+bias < size.Y {
								if lines[posY+d][posX-bias] == '#' && lines[posY+d+bias][posX+d-bias] == '#' {
									result++
								}
							}
						}
					}
				}

			}

		}
	}

	return result
}

func test1() int {
	return part1(file)
}

func test1fast() int {
	return part1fast(file)
}

func test2() int {
	return part2(file)
}

func test2fast() int {
	return part2fast(file)
}

var file = inputFile

// var file = sampleFile

func main() {
	fmt.Printf("Part 1: %d\n", part1(file))
	fmt.Printf("Part 1 fast: %d\n", part1fast(file))
	fmt.Printf("Part 2: %d\n", part2(file))
	fmt.Printf("Part 2 fast: %d\n", part2fast(file))
}

// Part 1: 303
// Part 2: 1147
