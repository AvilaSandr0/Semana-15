package main

import "fmt"

// fib calcula el n-ésimo número de Fibonacci usando enfoque bottom-up (iterativo).
func fib(n int) int {
	if n <= 0 {
		return 0
	}
	if n == 1 {
		return 1
	}
	f := make([]int, n+1)
	f[0] = 0
	f[1] = 1
	for i := 2; i <= n; i++ {
		f[i] = f[i-1] + f[i-2]
	}
	return f[n]
}

func main() {
	n := 9
	fmt.Printf("Numero Fibonacci es %d\n", fib(n))
}
