package main

func GetLastRune(s string) rune{
	runes := []rune(s)
	last_rune := runes[len(runes)-1]
	return last_rune
}
