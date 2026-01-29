package main

type Circle struct {
	Radius float32
	Diameter float32
	Area float32
	Perimeter float32
}

func GetCircle(r float32) Circle {
	var c Circle

	c.Radius  = r
	c.Diameter = 2*r
	c.Area = 3.14*r*r
	c.Perimeter = 2*3.14*r

	return c
}
