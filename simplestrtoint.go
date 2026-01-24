package main

import "math"

func SimpleStrToInt(s string) int {

	var val int

	r := []rune(s)

	length := len(r)

	for i:=0; i < length; i++ {

		//fmt.Println("exp = ", math.Pow(10, float64(length - 1 - i)))

		//fmt.Println("int = ", int(r[i] - '0'))

		val += (int(r[i] - '0')) * int(math.Pow(10, float64(length - 1- i)))
	}

	return val
}
