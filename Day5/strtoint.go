package main

// import "fmt"

func StrToInt(s string) int {

	var val int

	r := []rune(s)
	length_string := len(s)
	length := len(r)
	// fmt.Println("length = ", length)
	// fmt.Println("length_string = ", length_string)

	//if empty string, return 0 as invalid input
	if length == 0 {
		return 0
	}

	//checking if there is a leading sign
	if r[0] == '-' || r[0] == '+' {

		for i:=1; i <= length-1; i++ {

			partial_val := int(r[i] - '0')

			if partial_val < 0 || partial_val > 9 {
				return 0
			}

			for j := length - i - 1; j > 0; j-- {
				partial_val = partial_val*10
				}

			val += partial_val
		}

	//changing sign for negative number
		if r[0] == '-' {
		  val = -1 * val
		}
	//case when there is no sign
	} else {

		for i:=0; i <= length-1; i++ {

			partial_val := int(r[i] - '0')

			if partial_val < 0 || partial_val > 9 {
				return 0
			}

			for j := length - i - 1; j > 0; j-- {
				partial_val = partial_val*10
				}

			val += partial_val
		}
	}

	return val
}

// func main() {
// 	fmt.Println(StrToInt(":)<?@😊"))
// }
