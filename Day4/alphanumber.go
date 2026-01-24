cd ..
package main

func AlphaNumber(n int) string {

	str_map_int := ""

	m := n

	if m == 0 {
		return "a"
	}

	if n < 0 {
		n = (-1) * n
		}

	for i := n; i >= 1; i = n {

		j := n%10

		r := rune(97 + j)

		str_map_int = string(r) + str_map_int

		n = int(n/10)
		}

	if m <= 0 {
		str_map_int = "-" + str_map_int
		}

	return str_map_int
	}
