package tasks

import (
	"fmt"

	"lab5-interfaces/shapes"
)


func Task4And5() {
	
	figures := []shapes.Shape{
		shapes.Rectangle{Width: 10, Height: 5},
		shapes.Circle{Radius: 3},
		shapes.Rectangle{Width: 4, Height: 6},
		shapes.Circle{Radius: 2},
		shapes.Rectangle{Width: 3, Height: 3},
	}

	
	fmt.Println("\nПлощади через shapes.PrintAreas():")
	shapes.PrintAreas(figures)

}
