package main

import "fmt"
func main() {
	fmt.Println(SortIntegerTable([]int{2, 0, 5, 4, 1, 3}))
}

func SortIntegerTable(table []int) []int {

	for  i := 0; i < len(table)-2; i++{

		for j := 0; j < len(table)-i-1; j++ {

			if table[j] > table[j+1] {
				table[j], table[j+1] = table[j+1], table[j]
				fmt.Println(table)
				}
			}
		}
	return table
	}
