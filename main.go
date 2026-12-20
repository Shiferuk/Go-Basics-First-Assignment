package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"assignment/bank"
	"assignment/company"
	"assignment/library"
	"assignment/shapes"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	lib := library.NewLibrary()
	account := bank.NewBankAccount("KZ001", "Nurdaulet")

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
			shapes.Run()
		case "3":
			company.Run()
		case "4":
			account.RunMenu(scanner)
		case "0":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid option.")
		}
	}
}
