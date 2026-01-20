package main

func ReverseAlphabetValue(ch rune) rune {

        //center the rune around lower case english alphabets
        c := ch - 'a'

        //typecast the rune into int, and increment by the step
        //modulo with 26 allows to loop back through 26 alphabets
        new_c := 26 - int(c) - 1

        //shifting typecasting integer value back to  rune data type
        return 'a' + rune(new_c)

}
