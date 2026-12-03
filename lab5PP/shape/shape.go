package shape

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
}

type Rectangle struct {
	Width  float64
	Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func PrintAreas(shapes []Shape) {
	for i, s := range shapes {
		fmt.Printf("Фигура %d: площадь = %.2f\n", i+1, s.Area())
	}
}
