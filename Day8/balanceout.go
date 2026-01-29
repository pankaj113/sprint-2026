package main

func BalanceOut(arr []bool) []bool {

	length := len(arr)
	countT := 0
	countF := 0

	for i := 0; i < length; i++ {
		if arr[i] {
			countT += 1
		} else {
			countF += 1
		}
	}

	imbalance := countT - countF

	if  imbalance > 0 {
		for i := 1; i <= imbalance; i++ {
			arr = append (arr, false)
		}
	} else if imbalance < 0 {
		for i := 1; i <= -imbalance; i++ {
			arr = append (arr, true)
	}
	}

	return arr
}
