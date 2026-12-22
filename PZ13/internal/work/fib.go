package work

func Fib(n int) int {
	if n < 2 {
		return n
	}
	return Fib(n-1) + Fib(n-2)
}
func FibFast(n int) int {
	a, b := 0, 1
	for j := 0; j < n; j++ {
		a, b = b, a+b
	}
	return a
}
