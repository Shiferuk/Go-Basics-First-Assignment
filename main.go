package main

import (
	"assignment/library"
	"assignment/shapes"
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	lib := library.NewLibrary()

	for {
		fmt.Println("\n=== Main menu ===")
		fmt.Println("1. Library  2. Shapes  3. Company  4. Bank  0. Exit")
		fmt.Print("> ")

		if !scanner.Scan() {
			return
		}

		switch strings.TrimSpace(scanner.Text()) {
		case "1":
			lib.RunMenu(scanner)
		case "2":
			list := []shapes.Shape{
				shapes.Rectangle{Width: 3, Height: 4},
				shapes.Circle{Radius: 1},
				shapes.Square{Side: 2},
				shapes.Triangle{SideA: 3, SideB: 4, SideC: 5},
			}
			for _, s := range list {
				fmt.Printf("%T: area %.2f, perimeter %.2f\n", s, s.Area(), s.Perimeter())
			}
		case "3", "4":
			fmt.Println("Not implemented yet.")
		case "0":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid option.")
		}
	}
}
