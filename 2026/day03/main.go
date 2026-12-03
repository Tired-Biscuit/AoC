package main

import (
	"bytes"
	_ "embed"
	"encoding/gob"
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

type hash []byte

var N = Vect{0, -1}
var E = Vect{1, 0}
var S = Vect{0, 1}
var W = Vect{-1, 0}

var CARDINALS = []Vect{N, E, S, W}

func (pos Pos) move(vector Vect, links map[Pos]Pos, walls map[Pos]struct{}) {
}

func Hash(s []Pos) hash {
	var b bytes.Buffer
	gob.NewEncoder(&b).Encode(s)
	return hash(b.String())
}

func Compare(a, b hash) bool {
	a = append(a, b...)
	c := 0
	for _, x := range a {
		c ^= int(x)
	}
	return c == 0
}

func look_left(possible_squares map[Pos]int, trees []Pos, from Pos, size Vect, found_hashes []hash) []hash {
	new_found_hashes := found_hashes
	fmt.Println("Look left from", from.String())
	add := true

	// for _, pos := range trees {
	// 	fmt.Println("tree", pos.String())
	// }

	for col := from.X; 0 < col; col-- {
		if col != from.X && possible_squares[Pos{col, from.Y}] == 1 {
			add = (len(new_found_hashes) == 0)
			new_trees := append(trees, Pos{col, from.Y})
			for _, hash := range new_found_hashes {
				if Compare(Hash(new_trees), hash) {
					add = false
					for _, pos := range trees {
						fmt.Println("tree", pos.String())
					}
					fmt.Println("already here!")
				}
			}

			if add {
				new_found_hashes = append(new_found_hashes, Hash(new_trees))
				fmt.Println("Found a square!")
			}
		}
	}

	return new_found_hashes
}

func look_down(possible_squares map[Pos]int, trees []Pos, from Pos, size Vect, found_hashes []hash) []hash {
	new_found_hashes := found_hashes
	fmt.Println("Look down from", from.String())
	// for _, pos := range trees {
	// 	fmt.Println("tree", pos.String())
	// }

	for row := from.Y; row < size.Y; row++ {
		if row != from.Y && possible_squares[Pos{from.X, row}] == 1 {
			new_trees := append(trees, Pos{from.X, row})
			new_found_hashes = look_left(possible_squares, new_trees, Pos{from.X, row}, size, new_found_hashes)
		}
	}

	return new_found_hashes
}

func look_right(possible_squares map[Pos]int, trees []Pos, start Pos, size Vect, found_hashes []hash) []hash {

	new_found_hashes := found_hashes
	fmt.Println("Look right from", start.String())

	for col := start.X; col < size.X; col++ {
		if col != start.X && possible_squares[Pos{col, start.Y}] == 1 {
			new_trees := append(trees, Pos{col, start.Y})
			new_found_hashes = look_down(possible_squares, new_trees, Pos{col, start.Y}, size, new_found_hashes)
		}
	}

	return new_found_hashes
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

func test1() int {
	return part1(file)
}

func test2() int {
	return part2(file)
}

var file = inputFile

// var file = sampleFile

func main() {
	fmt.Printf("Part 1: %d\n", part1(file))
	fmt.Printf("Part 2: %d\n", part2(file))
}

// Part 1: 303
// Part 2: 1147
