package main

// func main() {
// 	fmt.Println(ToThePowerIterative(-0,0))
// }

func ToThePowerIterative(n int, power int) int {

	if n == 0 {
		if power == 0 {
			return 1
		} else {
			return 0
		}
	}

	if power < 0 {
		return 0
	}

	ttp := 1

	for i:=0; i<power; i++ {
		ttp = ttp * n
	}
	return ttp
}
