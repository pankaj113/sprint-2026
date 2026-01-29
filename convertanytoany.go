package main

import ("math")
// func main() {
// 	fmt.Println(ConvertAnyToAny("100001", "01", "0123456789"))
// }


func ConvertAnyToAny(nbr, baseFrom, baseTo string) string {

	n := ConvertAnyToDec(nbr, baseFrom)

	diff_base_n := NbrBase(n, baseTo)

	return diff_base_n

}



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


func NbrBase(n int, base string) string {
	b := len(base)

	if b < 2 {
		return "NV"
	}

	result := ""
	r := []rune(base)

	for i := 0; i < b; i++{
		for j := i+1; j < b; j++ {
			if r[i] == r [j] {
				return "NV"
			}
		}
	}
	for _,val := range r {
		if val == '+' || val == '-' {
			return "NV"
		}
	}

	isNeg := false

	if  n < 0 {
		n = n*(-1)
		isNeg = true
	}
	for n > 0 {
		remainder := n % b
		result = string(base[remainder]) + result
		// fmt.Println(result)
		n = n / b
	}

	if isNeg {
		result = "-" + result
	}
	return result
}
