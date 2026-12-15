package shapes

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct {
	Width, Height float64
}

func (r Rectangle) Area() float64 {
	A := r.Width * r.Height
	return A
}
func (r Rectangle) Perimeter() float64 {
	P := 2 * (r.Width + r.Height)
	return P
}
