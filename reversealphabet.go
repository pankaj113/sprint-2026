package main

// import "fmt"

const alphabet = "abcdefghijklmnopqrstuvwxyz"

func ReverseAlphabet(step int) string {
	reverse_step_alphabet := ""

	for i:=25; i>=0; i-=step {
		reverse_step_alphabet += string(alphabet[i])
	}
	return reverse_step_alphabet
}

// func main() {
// 	fmt.Println(ReverseAlphabet(5))
// }
