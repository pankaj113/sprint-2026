package main

// func main(){
// 	toConcat := []string{"Three", " Two", " One", " Go!"}
// 	fmt.Println(StrConcatWith(toConcat, "."))
// }
func StrConcatWith(strs []string, sep string) string {
	s := ""
	for i, val := range strs {
		if i < len(strs)-1 {
			val += sep
			}
		s += val
	}
	return s
}
