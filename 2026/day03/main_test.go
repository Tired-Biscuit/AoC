package main

import "testing"

func BenchmarkPart1(b *testing.B) {
	for range b.N {
		test1()
	}
}

func BenchmarkPart1Fast(b *testing.B) {
	for range b.N {
		test1fast()
	}
}

func BenchmarkPart2(b *testing.B) {
	for range b.N {
		test2()
	}
}

func BenchmarkPart2Fast(b *testing.B) {
	for range b.N {
		test2fast()
	}
}
