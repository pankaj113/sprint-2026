package main

// func main(){
// 	fmt.Println(NbrBase(-92, "acc"))
// }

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
