package main



// func main() {
// 	fmt.Println(FactorialIterative(9))
// }


func FactorialIterative(n int) int {
	factorial := 1

	if  n < 0 {
		return -1
	}

	if n == 0 || n == 1 {
		return 1
	}

	for i:=2; i<=n; i++ {
		factorial = factorial * i
	}

	return factorial
}
