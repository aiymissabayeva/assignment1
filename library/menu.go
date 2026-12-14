package library

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func RunMenu() {
	lib := NewLibrary()
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println("=== Library ===")
		fmt.Println("1. Add Book")
		fmt.Println("2. Borrow Book")
		fmt.Println("3. Return Book")
		fmt.Println("4. List Available Books")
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
			fmt.Print("Enter Book ID:")
			if !scanner.Scan() {
				return
			}
			id := scanner.Text()
			fmt.Print("Enter Title:")
			if !scanner.Scan() {
				return
			}
			title := scanner.Text()
			fmt.Print("Enter Author:")
			if !scanner.Scan() {
				return
			}
			author := scanner.Text()
			book := Book{ID: id, Title: title, Author: author, IsBorrowed: false}
			err := lib.AddBook(book)
			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Book added successfully")
			}
		case 2:
			fmt.Print("Enter Book ID:")
			if !scanner.Scan() {
				return
			}
			id := scanner.Text()
			err := lib.BorrowBook(id)
			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Book borrowed successfully")
			}
		case 3:
			fmt.Print("Enter Book ID:")
			if !scanner.Scan() {
				return
			}
			id := scanner.Text()
			err := lib.ReturnBook(id)
			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Book returned successfully")
			}
		case 4:
			books := lib.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No books available")
			} else {
				for _, book := range books {
					fmt.Printf("ID: %s, Title: %s, Author: %s\n", book.ID, book.Title, book.Author)
				}
			}
		case 0:
			return
		default:
			fmt.Println("Invalid choice")
		}
	}
}
