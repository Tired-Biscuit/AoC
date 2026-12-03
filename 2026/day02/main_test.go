package main

import "testing"

var sink int

func runWithTotal(b *testing.B, fn func() int) {
	b.ResetTimer()
	var r int
	for i := 0; i < b.N; i++ {
		r = fn()
	}
	sink = r
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/1e6, "total-ms")
}

func BenchmarkPart1(b *testing.B) {
	b.Run("impl=dynamic", func(b *testing.B) { runWithTotal(b, test1) })
	b.Run("impl=static", func(b *testing.B) { runWithTotal(b, test1static) })
}

func BenchmarkPart2(b *testing.B) {
	b.Run("impl=dynamic", func(b *testing.B) { runWithTotal(b, test2) })
	b.Run("impl=static", func(b *testing.B) { runWithTotal(b, test2static) })
}
