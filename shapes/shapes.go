package shapes

import "math"

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct {
	Width, Height float64
}

func (r Rectangle) Area() float64 {
	result := r.Width * r.Height
	return result
}
func (r Rectangle) Perimeter() float64 {
	result := 2 * (r.Width + r.Height)
	return result
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	result := math.Pi * math.Pow(c.Radius, 2)
	return result
}

func (c Circle) Perimeter() float64 {
	result := 2 * math.Pi * c.Radius
	return result
}

type Square struct {
	Side float64
}

func (s Square) Area() float64 {
	result := math.Pow(s.Side, 2)
	return result
}

func (s Square) Perimeter() float64 {
	result := 4 * s.Side
	return result
}
