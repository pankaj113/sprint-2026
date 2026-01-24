package main

func SimpleStrToInt(s string) int {

	var val int

	r := []rune(s)

	length := len(r)

	for i:=0; i <= length-1; i++ {

		partial_val := int(r[i] - '0')

		for j := length - i - 1; j > 0; j-- {
			partial_val = partial_val*10
			}

		val += partial_val
	}

	return val
}
