package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"

	"github.com/aiymissabayeva/assignment1/bank"
	"github.com/aiymissabayeva/assignment1/company"
	"github.com/aiymissabayeva/assignment1/library"
	"github.com/aiymissabayeva/assignment1/shapes"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	lib := library.NewLibrary()
	account := &bank.BankAccount{
		AccountNumber: "A001",
		HolderName:    "Aiym",
		Balance:       15000,
	}
	for {
		fmt.Println("===Main Menu===")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Exit")
		fmt.Print("Enter your choice: ")
		if !scanner.Scan() {
			return
		}
		choice, err := strconv.Atoi(scanner.Text())
		if err != nil {
			fmt.Println("Invalid input")
			continue
		}
		switch choice {
		case 1:

			library.RunMenu(scanner, lib)
		case 2:
			shapes.Run()
		case 3:
			company.Run()
		case 4:
			bank.RunMenu(scanner, account)
		case 0:
			return
		default:
			fmt.Println("Invalid choice")
		}
	}
}
