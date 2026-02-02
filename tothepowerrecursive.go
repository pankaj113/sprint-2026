package main


// func main(){
// 	fmt.Println(ToThePowerRecursive(2, 10))
// }

func ToThePowerRecursive(n int, power int) int{
	if n == 0 {
		if power == 0 {
			return 1
		} else {
			return 0
		}
	}

	if power < 0 {
		return 0
	} else if power == 0 {
		return 1
	}

	ttp := n

	if  power > 1 {

		power--

		ttp = ttp * ToThePowerRecursive(n, power)
	}

	return ttp
}
