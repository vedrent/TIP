package work

import "testing"

func TestSame(t *testing.T) {
	for i := 0; i <= 30; i++ {
		if Fib(i) != FibFast(i) {
			t.Fatal(i)
		}
	}
}

var sink int

func BenchmarkFib(b *testing.B) {
	for b.Loop() {
		sink = Fib(30)
	}
}
func BenchmarkFibFast(b *testing.B) {
	for b.Loop() {
		sink = FibFast(30)
	}
}
