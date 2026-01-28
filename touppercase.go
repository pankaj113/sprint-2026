package main

func ToUpperCase(s string) string {
	r := []rune(s)
	upper_s := ""
	for _, val := range r {
		if val >=97 && val <= 122 {
			val = val - 32
		}
		upper_s += string(val)
	}
	return upper_s
}
