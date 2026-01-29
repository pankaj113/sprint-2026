package main

import "fmt"

// we create a function to come up with the right sequence of digits
// the number of digits in each sequence will be the received input n
// we will have something like- result = append(result, pri(arr))

func CombN(n int) []string {

	arr := make([]int, n)

	recu(0, 0, n, arr)

}

func recu(incre int, counter int, n int, arr []int) string {

	result := ""

	if counter == n {
		result = result + pri(arr) + ", "
		}

	for i := incre; i <= 9; i++{
		arr[counter] = i

		recu(incre+1, counter+1)
		}
	}


//function to convert array of integers to a string
func pri(arr []int) string{
	u := ""
	for i:=0; i<len(arr); i++ {
		u += fmt.Sprintf("%d", arr[i])
		u
		}
	return u
	}

func main(){
	fmt.Println(CombN(2))
}
