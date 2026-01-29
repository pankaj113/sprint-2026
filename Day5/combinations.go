package main

import "fmt"

func Combinations() string{
	unique_triplets := ""

	for i := 0; i <= 7; i++ {
		for j := i + 1; j <= 8; j++ {
			for k := j + 1; k <= 9; k++ {
				unique_triplets += fmt.Sprintf("%d%d%d", i, j, k)

				if i < 7{
					unique_triplets += ", "
				}
			}
		}
	}
	return unique_triplets

}

// func main(){
// 	fmt.Print(Combinations())
// }
