package shapes

import (
	"fmt"
	"math"
)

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

type Triangle struct {
	SideA, SideB, SideC float64
}

func (t Triangle) Perimeter() float64 {
	result := t.SideA + t.SideB + t.SideC
	return result
}

func (t Triangle) Area() float64 {
	s := (t.SideA + t.SideB + t.SideC) / 2
	result := s * (s - t.SideA) * (s - t.SideB) * (s - t.SideC)
	return math.Sqrt(result)
}

func Run() {
	shapes := []Shape{
		Rectangle{4, 3},
		Circle{1},
		Square{2},
		Triangle{3, 4, 5},
	}
	for _, shape := range shapes {
		fmt.Printf("Type: %T, Area: %.2f, Perimeter: %.2f\n", shape, shape.Area(), shape.Perimeter())
	}
}
