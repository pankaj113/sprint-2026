package main

// func main() {
// 	fmt.Println(SubstrIndex("You can do it!", " od"))
// }

func SubstrIndex(s string, toFind string) int{

	length := len(s)
	f := len(toFind)

	if s == toFind {
		return 0
	}

	for i := 0; i < length - f; i++ {
		if s[i:i+f] == toFind {
			return i
		}
	}
	return -1
}
