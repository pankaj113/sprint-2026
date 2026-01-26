package main

func FilterBySum(arr [][]int, limit int) [][]int {

	// Just a learning note; not relevant to this code
	// In Go, slices are "reference types." When you write modified_arr = arr, both variables point to the same underlying data in memory.
	// var modified_arr [][]int = arr

	for i := 0; i < len(arr); i = i + 1 {

		sum := 0

		for j:=0; j < len(arr[i]); j++ {

			sum += arr[i][j]
		}

		if sum < limit {
			arr = append(arr[:i], arr[i+1:]...)
			i -= 1
		}
	}
	return arr
}
