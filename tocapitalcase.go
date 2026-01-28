package main

// func main() {
// 	fmt.Println(ToCapitalCase("Hello!     how do you Do?"))
// }

func ToCapitalCase(s string) string {
	r := []rune(s)

	capital_case_s := ""

	if IsLower(r[0]){
			capital_case_s += string(ToUpperCase(r[0]))
		} else {
			capital_case_s += string(r[0])
		}


	for i := 1; i < len(r); i++ {
		if IsSymbol(r[i]) && i < len(r)-1 {
			capital_case_s += string(r[i])
			if IsLower(r[i+1]) {
				capital_case_s += string(ToUpperCase(r[i+1]))
				i = i+1
			}

		} else if !IsSymbol(r[i-1])  {
			capital_case_s += string(ToLowerCase(r[i]))
		} else {
				capital_case_s += string(r[i])
			}
	}
	return capital_case_s
}

func ToUpperCase(r rune) rune {
	if r >=97 && r <= 122 {
		r = r - 32
		}
	return r
}

func ToLowerCase(r rune) rune {
	if r >=65 && r <= 90 {
		r = r + 32
		}
	return r
}

func IsLower(r rune) bool {
		if r < 97 || r > 122 {
			return false
		}
		return true
	}

func IsSymbol(r rune) bool {
		if !(r >=97 && r <= 122) && !(r >=65 && r <= 90) && !(r >= 48 && r <= 57) {
			return true
		}
		return false
	}
