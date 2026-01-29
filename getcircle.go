package main

type Circle struct {
	Radius float32
	Diameter float32
	Area float32
	Perimeter float32
}

func GetCircle(r float32) Circle {
	var c Circle

	Radius.c  = r
	Diameter.c = 2*r
	Area.c = 3.14*r*r
	Perimeter.c = 2*3.14*r

	return c
}
