package main

func BetweenLimits(from, to rune) string{

	if from > to {
		from, to = to, from
		}
	var inBetween string = ""
	
	for i := from + 1; i < to; i++ {
		inBetween = inBetween + string(i)
		}
	
	return inBetween
}
