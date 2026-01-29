package main

// func main() {
// 	s := "HowYOUhaveYOUyouYOUbeen?"
// 	fmt.Println(StrSplitBy(s, "YOU"))
// }

func StrSplitBy(s, sep string) []string {

	sep_length := len(sep)
	length := len(s)

	p := 0

	if length == 0 {
		return []string{}
	}

	str_slice := make([]string, 0, length)

	for i := 0; i <= length - sep_length; i++ {
		if s[i:i+sep_length] == sep {
			str_slice = append(str_slice, s[p:i])
			p = i + sep_length
		}
	}

	str_slice = append(str_slice, s[p:])
	return str_slice
}
