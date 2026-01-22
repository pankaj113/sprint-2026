package main

import "fmt"

func Countdown(n int) string {
	cntD := ""

	for i:=n; i > 0; i -= 2 {
		cntD += fmt.Sprintf("%d, ", i)
	}

	cntD += "0!"

	return cntD
}

// func main(){
// 	fmt.Print(Countdown(7))
// }
