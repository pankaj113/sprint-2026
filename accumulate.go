package main

func Accumulate(n int) int {

	var sum int = 0
	if n <= 0 {
		return sum
	} else {
		for i := 1; i <= n; i++ {
			sum = sum + i;
			}
		return sum

		}
	}
