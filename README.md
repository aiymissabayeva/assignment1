# Assignment 1 - Go Basics

## Description

This project contains four exercises implemented in Go. It demonstrates structs, methods, interfaces, maps, slices, packages and error handling.

## How to Run

1. Make sure Go is installed.
2. Open the terminal in the project folder.
3. Run the following command:

`go run .`

## Main Menu

- 1 - Library
- 2 - Shapes
- 3 - Company
- 4 - Bank
- 0 - Exit

## Exercise 1 - Library Management System

The library allows users to add, borrow, return and list available books. Books are stored in a map using their IDs as keys.

**Sample session:**

- Add book: B1, Harry Potter, J. K. Rowling.
- List available books: Harry Potter.
- Borrow book B1.
- List available books: No books available.
- Return book B1.
- List available books: Harry Potter.

Duplicate book IDs and invalid borrowing or returning operations are rejected.

## Exercise 2 - Shapes and Interfaces

The program calculates the area and perimeter of four shapes using the Shape interface.

**Sample output:**

- Type: shapes.Rectangle, Area: 12.00, Perimeter: 14.00
- Type: shapes.Circle, Area: 3.14, Perimeter: 6.28
- Type: shapes.Square, Area: 4.00, Perimeter: 8.00
- Type: shapes.Triangle, Area: 6.00, Perimeter: 12.00

## Exercise 3 - Employee Management System

The company stores full-time and part-time employees in a map using the Employee interface.

**Sample output:**

- Full-time employee: Anna, monthly salary: 200000.00.
- Part-time employee: John, hourly rate: 1500.00, hours worked: 176, salary: 264000.00.

Duplicate employee IDs are rejected.

## Exercise 4 - Bank Account Simulation

The bank account allows users to deposit money, withdraw money, check the balance and view transaction history.

**Sample session:**

- Initial balance: 15000.00
- Deposit: 1000.00
- Withdraw: 500.00
- Current balance: 15500.00
- Transaction history: Deposit 1000.00, Withdraw 500.00.

Invalid amounts and withdrawals above the current balance are rejected. Only successful transactions are recorded.

## Code Verification

To check the project, run:

`go vet ./...`
