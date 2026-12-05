package main

import "testing"

func BenchmarkPart1(b *testing.B) {
	for range b.N {
		part1()
	}
}

func BenchmarkPart2(b *testing.B) {
	for range b.N {
		part2()
	}
}
