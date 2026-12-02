package tasks

import (
	"fmt"
	"lab5-interfaces/shapes"
)


func Task3() {
	
	c := shapes.Circle{Radius: 5}

	fmt.Printf("Круг: %v\n", c)
	fmt.Printf("Радиус:      %.2f\n", c.Radius)
	fmt.Printf("Площадь:     %.4f\n", c.Area())


	c2 := shapes.Circle{Radius: 2.5}
	fmt.Printf("\nВторой круг: %v\n", c2)
	fmt.Printf("Площадь: %.4f\n", c2.Area())

	
}
