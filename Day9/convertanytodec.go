package main

import ("math")

// func main() {
// 	fmt.Println(ConvertAnyToDec("bbbac", "-abc"))
// 	}

func ConvertAnyToDec(s string, base string) int {
	b := len(base)

	r := []rune(base)
	if b < 2 {
		return 0
	}

	for i := 0; i < b; i++{
		for j := i+1; j < b; j++ {
			if r[i] == r [j] {
				return 0
			}
		}
	}

	for _,val := range r {
		if val == '+' || val == '-' {
			return 0
		}
	}

	dec_val := 0
	p := 0
	t := len(s)

	for i := 0; i < len(s); i++ {
		p = SubstrIndex(base, string(s[i])) //position of char in the base string
		// fmt.Println("p = ", p)
		dec_val += p * int(math.Pow(float64(b),float64(t-1)))
		t--  //position in the given string
		// fmt.Println("dec_val = ", dec_val)
	}
	return dec_val
}

func SubstrIndex(s, toFind string) int {
	length := len(s)
	f := len(toFind)
	if s == toFind {
		return 0
	}
	for i := 0; i <= length - f; i++ {
		if s[i:i+f] == toFind {
			return i
		}
	}
	return -1
}
