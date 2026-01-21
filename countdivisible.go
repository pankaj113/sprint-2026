package main

func CountDivisible(from, to, step, divisor int) int {

	count := 0

	if step <= 0 || divisor == 0 || from > to {
		return 0
	} else {
		for i := from; i < to; i += step {
			if i%divisor == 0 {
				count++
			}
		}
	}

	return count
}
