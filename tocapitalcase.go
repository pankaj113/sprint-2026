package main

import "fmt"

func main() {
	fmt.Println(ToCapitalCase("Rjkqu[E[%Gywnhonvu:Wg)X2/L8vhv)Ag8fdqhnyY"))
}

func ToCapitalCase(s string) string {
	r := []rune(s)
	if len(r) == 0 {
		return ""
	}

	capital_case_s := ""

	if IsLower(r[0]){
			capital_case_s += string(ToUpperCase(r[0]))
		} else {
			capital_case_s += string(r[0])
		}

	if len(r) == 1{
		return capital_case_s
	}

	for i := 1; i < len(r)-1; i++ {
		if IsSymbol(r[i]) {
			capital_case_s += string(r[i])
			if IsLower(r[i+1]) {
				capital_case_s += string(ToUpperCase(r[i+1]))
				i= i+1
			}

		} else if !IsSymbol(r[i-1])  {
			capital_case_s += string(ToLowerCase(r[i]))
		} else {
				capital_case_s += string(r[i])
			}
	}

	if IsSymbol(r[len(r)-2]) {
		capital_case_s += string(ToUpperCase(r[len(r)-1]))
	} else {
			capital_case_s += string(ToLowerCase(r[len(r) - 1]))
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
