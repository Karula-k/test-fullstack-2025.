package main

import (
	"math"
)

func main() {
	println("Factorial of 5:", f(5))
}

func factorial(n int) int64 {
	if n == 0 {
		return 1
	}
	result := int64(1)
	for i := 2; i <= n; i++ {
		result *= int64(i)
	}
	return result
}

func f(n int) int64 {
	fact := float64(factorial(n))
	pow := math.Pow(2, float64(n))
	return int64(math.Ceil(fact / pow))
}
