package main

import "fmt"

func Pairs() string {

	two_two_digit_pair := ""

	for i:=0; i<99; i++ {
		for j:=i+1; j<100; j++ {

					two_two_digit_pair += fmt.Sprintf("%02d %02d", i,j)

					if !(i==98 && j==99){
						two_two_digit_pair += ", "
					}

					}
				}
	return two_two_digit_pair
}

// func main() {
// 	fmt.Print(Pairs())
// }
