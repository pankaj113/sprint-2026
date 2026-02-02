package main

import "fmt"

func main() {
	fmt.Println(FactorialRecursive(9))
}

func FactorialRecursive(n int) int {

	if n < 0 {
		return -1
	}

	if n == 0 {
		return 1
	}

	factorial := n

	if n > 1 {
		n--
		factorial = factorial * FactorialRecursive(n)
	}
	return factorial
}
