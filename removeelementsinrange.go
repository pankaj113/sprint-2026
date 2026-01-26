package main

import "fmt"

func RemoveElementsInRange(arr []float64, from, to int) []float64 {

	// checking if from > to, if true swapping the values
	if  from > to {
		from, to = to, from
	}

	// checking if both indices are negative
	if to < 0 {
		return arr
	}

	// checking if from is negative, setting from = 0
	if  from < 0 {
		from = 0
	}

	length := len(arr)

	// if to greater than length of array, setting to = length - 1
	if to > length {
		to = length
	}

	modified_arr := append(arr[:from], arr[to:]...)

	return modified_arr
}

func main() {
	fmt.Println(RemoveElementsInRange([]float64{10., .8, -.4, 20., 7.7, 3.}, 10, 1))
}
