package main

func ToCapitalCase(s string) string {
	r := []rune(s)
	capital_case_s := ""

	for i := 0; i < len(r); i++ {

		if i == 0 {

			capital_case_s += string(ToUpperCase(r[i]))

		}	else if !(r[i] >=97 && r[i] <= 122) && !(r[i] >=65 && r[i] <= 90) && !(r[i] >= 48 && r[i] <= 57) && i<len(r)-1 {
			capital_case_s += string(r[i])
			capital_case_s += string(ToUpperCase(r[i+1]))
			i = i + 1

		} else {

			capital_case_s += string(ToLowerCase(r[i]))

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
