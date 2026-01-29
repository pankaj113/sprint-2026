package main

// func main() {
// 	fmt.Println(StrCompare("Day", "ay"))
// }

func StrCompare(a, b string) int {
	if a == b {
		return 0
	} else if a > b {
		return 1
	} else {
		return -1
	}
}
