
package shapes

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

func (r Rectangle) String() string {
	return fmt.Sprintf("Rectangle(%.2f x %.2f)", r.Width, r.Height)
}


type Circle struct {
	Radius float64
}


func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) String() string {
	return fmt.Sprintf("Circle(r=%.2f)", c.Radius)
}


func PrintAreas(shapes []Shape) {
	fmt.Println("Площади фигур:")
	for i, s := range shapes {
		fmt.Printf("  [%d] %-25v - %.2f\n", i, s, s.Area())
	}
}
