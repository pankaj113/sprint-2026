package main

func StrReverse(s string) string {

	length := len(s)
	runes := []rune(s)
	rev_str := ""

	for i:=0; i < length; i++ {
		rev_str += string(runes[length-1-i])
	}

	return rev_str
}
