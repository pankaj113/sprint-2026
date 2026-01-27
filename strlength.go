package main

func StrLength(s string) []int {

	runes := []rune(s)
	num_runes := len(runes)
	byte_len := len(s)

	result := []int{num_runes, byte_len}

	return result
	}
