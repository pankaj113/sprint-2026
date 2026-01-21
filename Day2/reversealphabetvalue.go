package main

func ReverseAlphabetValue(ch rune) rune {

        //center the rune around lower case english alphabets
        c := ch - 'a'

        //typecast the rune into int
        //sum of reverse alphabets will be constant
        //i expected the sum to be 26, but the sum is 25
        // likely reason is that the count begins from 0
        new_c := 26 - int(c) - 1

        //shifting typecasting integer value back to  rune data type
        return 'a' + rune(new_c)

}
