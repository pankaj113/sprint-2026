package main

import "strconv"

func Countdown(n int) string {
	cntD := ""

	for i:=n; i > 0; i -= 2 {
		cntD += strconv.Itoa(i)
		cntD += ", "
	}

	cntD += "0!"

	return cntD
}
