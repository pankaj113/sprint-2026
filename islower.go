package main

import "fmt"
func main(){
	fmt.Println(IsLower("helo"))
}

func IsLower(s string) bool {
	runes := []rune(s)
	for _,val:= range runes{
		if val < 97 || val > 122 {
			return false
		}
	}
	return true

}
