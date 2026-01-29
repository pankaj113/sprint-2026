package main

func GenerateRange(min, max int) []int {

	if min >= max {
		return make([]int, 0)
	}

	a := make([]int, max-min)

	for i := 0; i <= max-min-1; i++ {
		a[i] = min + i
	}
	return a
}
