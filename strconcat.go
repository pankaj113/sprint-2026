package main

func StrConcat(s1, s2, delim string) string{
	//string of strings
	s = string{s1, s2}
	return strings.Join(s, delim)
}
