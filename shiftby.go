package main

func ShiftBy(r rune, step int) rune {
	
	//center the rune around lower case english alphabets
	c := r - 'a'
	
	//typecast the rune into int, and increment by the step
	//modulo with 26 allows to loop back through 26 alphabets
	new_c := (int(c) + step) % 26

	//shifting typecasting integer value back to  rune data type
	return 'a' + rune(new_c)

}
