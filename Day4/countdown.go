package main

func Countdown(n int) string {
	cntD := ""

	for i:=rune(n+48); i > 48; i -= 2 {
		cntD += string(i) + ", "
	}

	cntD += "0!"
	return cntD
}
