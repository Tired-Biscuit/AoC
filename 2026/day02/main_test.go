package main

import "testing"

func BenchmarkPart1(b *testing.B) {
	b.Run("impl=dynamic", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			test1()
		}
	})
	b.Run("impl=static", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			test1static()
		}
	})
}

func BenchmarkPart2(b *testing.B) {
	b.Run("impl=dynamic", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			test2()
		}
	})
	b.Run("impl=static", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			test2static()
		}
	})
}
