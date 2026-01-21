package main

func FindDividend(from, to, divisor int) int {

	if divisor == 0 || from > to {
		return -1
	} else { 
		for i := from; i < to; i++ {
			if i%divisor == 0 {
				return i
			}
		}
		return -1
	}


}
