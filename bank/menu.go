package bank

import (
	"bufio"
	"fmt"
	"strconv"
)

func RunMenu(scanner *bufio.Scanner, account *BankAccount) {
	for {
		fmt.Println("=== Bank Account ===")
		fmt.Println("1. Deposit")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Balance")
		fmt.Println("4. Transaction history")
		fmt.Println("0. Back")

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
			fmt.Print("Enter amount: ")
			if !scanner.Scan() {
				return
			}
			amount, err := strconv.ParseFloat(scanner.Text(), 64)
			if err != nil {
				fmt.Println("Invalid amount")
				continue
			}
			err = account.Deposit(amount)
			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Deposit successful")
			}
		case 2:
			fmt.Print("Enter amount: ")
			if !scanner.Scan() {
				return
			}
			amount, err := strconv.ParseFloat(scanner.Text(), 64)
			if err != nil {
				fmt.Println("Invalid amount")
				continue
			}
			err = account.Withdraw(amount)
			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Withdraw successful")
			}
		case 3:
			result := account.GetBalance()
			fmt.Printf("Current balance: %.2f\n", result)
		case 4:
			fmt.Println("=== Transaction history ===")
			if len(account.Transactions) == 0 {
				fmt.Println("No transaction yet")
			} else {
				for _, transaction := range account.Transactions {
					fmt.Println(transaction)
				}
			}
		case 0:
			return
		default:
			fmt.Println("Invalid choice")
		}
	}
}
