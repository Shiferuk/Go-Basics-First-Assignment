package main

import (
	"assignment/library"
	"assignment/shapes"
	"fmt"
)

func main() {
	lib := library.NewLibrary()
	lib.RunMenu()

	list := []shapes.Shape{
		shapes.Rectangle{Width: 2, Height: 3},
		shapes.Circle{Radius: 1},
		shapes.Square{Side: 4},
		shapes.Triangle{SideA: 3, SideB: 4, SideC: 5},
	}
	for _, s := range list {
		fmt.Printf("%T: area %.2f, perimeter %.2f\n", s, s.Area(), s.Perimeter())
	}
}
