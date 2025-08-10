package main

import (
	"fmt"
	"math"
)

func main() {
	result := IsPrime(10)
	result1 := IsPrime(11)
	fmt.Println(result)
	fmt.Println(result1)
}

func IsPrime(n int) bool {
	if n <= 1 {
		return false
	}
	for i := 2; i <= int(math.Sqrt(float64(n))); i++ {
		if n%i == 0 {
			return false
		}
	}
	return true
}
