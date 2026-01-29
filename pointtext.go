package main

import "fmt"

type Point struct {
	X float32
	Y float32
	Text string
}

func PointText(p Point) Point {
	var p2 Point

	p2.X = p.X
	p2.Y = p.Y

	p2.Text = fmt.Sprintf("Text at (%f, %f)", p2.X, p2.Y)

	return p2
}
