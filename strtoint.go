package main

func StrToInt(s string) int {

	var val int

	r := []rune(s)

	length := len(r)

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

		if r[0] == '-' {
		  val = -1 * val
		}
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
