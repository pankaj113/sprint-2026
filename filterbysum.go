package main

func FilterBySum(arr [][]int, limit int) [][]int {

	var result [][]int

	for i, row := range arr {

		sum := 0

		for j := range row {

			sum += arr[i][j]
		}

		if sum >= limit {
			result = append(result, row)
		}
	}

	return result
}
