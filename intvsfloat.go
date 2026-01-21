package main

func IntVsFloat(i int, f float32) string {
	var float_i float32 = float32(i)
	if float_i > f {
		return "Integer"
	} else if f > float_i {
		return "Float"
	} else {
		return "Same"
	}
}
