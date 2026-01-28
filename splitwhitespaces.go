package main

// func main() {
// 	fmt.Println(SplitWhitespaces("Hello! How have you been?"))
// }

func SplitWhitespaces(s string) []string {

	r := []rune(s)
	length := len(r)

	p := 0

	str_slice := make([]string, 0, length)

	for i, val := range r {
		if IsSpace(val) {
			str_slice = append(str_slice, string(r[p:i]))
			p = i+1
		}
	}
	str_slice = append(str_slice, string(r[p:]))
	// fmt.Println(len(str_slice))
	return str_slice
}

func IsSpace(r rune) bool {
	return r == ' ' || r == '\t' || r == '\n'
}
