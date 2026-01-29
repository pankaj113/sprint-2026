package main

type Point struct {
	X float32
	Y float32
	Text string
}

func MakePoint(x, y float32, text string) Point {
	var p Point
	p.X = x
	p.Y = y
	p.Text = text

	return p
}
