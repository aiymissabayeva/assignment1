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
	area := r.Width * r.Height
	return area
}
func (r Rectangle) Perimeter() float64 {
	perimeter := 2 * (r.Width + r.Height)
	return perimeter
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	area := math.Pi * math.Pow(c.Radius, 2)
	return area
}

func (c Circle) Perimeter() float64 {
	perimeter := 2 * math.Pi * c.Radius
	return perimeter
}

type Square struct {
	Side float64
}

func (s Square) Area() float64 {
	area := math.Pow(s.Side, 2)
	return area
}

func (s Square) Perimeter() float64 {
	perimeter := 4 * s.Side
	return perimeter
}

type Triangle struct {
	SideA, SideB, SideC float64
}

func (t Triangle) Perimeter() float64 {
	perimeter := t.SideA + t.SideB + t.SideC
	return perimeter
}

func (t Triangle) Area() float64 {
	semiPerimeter := (t.SideA + t.SideB + t.SideC) / 2
	areaSquared := semiPerimeter * (semiPerimeter - t.SideA) * (semiPerimeter - t.SideB) * (semiPerimeter - t.SideC)
	return math.Sqrt(areaSquared)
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
