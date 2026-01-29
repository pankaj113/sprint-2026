package main

func IsNumeric(s string) bool {
	runes := []rune(s)
	for _,val := range runes {
		if val < 48 || val > 57 {
			return false
		}
	}
	return true
}
