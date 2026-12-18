## 1. Maps and Slices

In `library/library.go`, I use map because books are identified by their IDs. The ID is the key, and Book struct is value, so they are connected as key-value pairs. I can borrow or return a book directly by its ID without searching by its title. In `bank/bank.go`, I use a slice because `Deposit()` and `Withdraw()` append new transaction records and preserve their order. If I used a slice for books, I would need a loop to find a book by ID. If I used a map for transactions, their order wouldn't be guaranteed.

## 2. Pointer Receiver

In `bank/bank.go`, the Deposit() method needs a pointer receiver because it changes original bank account. If we change it to the value receiver it would change only the copy. I tested this by removing * sign and depositin 1000. Yes, the deposit method was done successfully, but balance and history transactions didn't change at all. With a pointer receiver balance change to 16000.00 and transaction history was updated.

## 3. Interfaces and Polymorphism

In `company/company.go`, I use one map to store two different types of employees because they have same `Employee` interface. Both `FullTimeEmployee` and `PartTimeEmployee` have their own `GetDetails()` method. In `ListEmployees()`, we use a loop and call `e.GetDetails()` for each employee. Go knows which method to call because it knows actual type of each employee stored in the interface. That's why we don't need to create separate loops for different types of employees.

## 4. Insertion Order

In `library/library.go`, I use a map, but a map doesn't guarantee the order of books. So for solving this problem, I would add a new slice called `BookOrder []string` to the `Library` struct. In `AddBook()`, I would append the ID of each successfully added book to this slice. In `ListAvailableBooks()`, I would use a loop through this slice instead of map and check if each book is available. That's why we can still find books by ID and also display them in the order they were added.

## Checkpoint – week 2 practice, 18.12.2026

Aiym, SE-2524. Reviewer: Zhannur.

### Summary

- Ping-pong: answered 2 card(s) (✓ 2, ~ 0, ✗ 0), asked or judged 4.
- Sabotage: found the bug in 0:45, 0 hint(s) – Lost side.
- Recall: 5 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note                |
| --- | -------------------- | ------ | ------------------- |
| 1   | go run, menu, go vet | Passed | the output is empty |
| 2   | Library errors       | Passed | –                   |
| 3   | Shapes 3-4-5         | Passed | –                   |
| 4   | Bank edge cases      | Passed | –                   |

- The clearest name, and why: ListAvailableBooks - clearly describes what the method returns
- The least clear name, and why: result - the name does not explain what value it stores.

#### Requirements sweep

| ID  | Requirement                                                                       | Result | Note |
| --- | --------------------------------------------------------------------------------- | ------ | ---- |
| P1  | Four lowercase packages; only main.go has package main                            | OK     | –    |
| P2  | go run . works and go vet ./... is clean                                          | OK     | –    |
| L1  | Book has ID (string), Title, Author, IsBorrowed (bool)                            | OK     | –    |
| L2  | Library keeps a map[string]Book; NewLibrary() *Library makes the map              | OK     | –    |
| L3  | AddBook refuses a duplicate ID                                                    | OK     | –    |
| L4  | BorrowBook refuses a missing or already borrowed book                             | OK     | –    |
| L5  | ReturnBook refuses a missing or not borrowed book                                 | OK     | –    |
| L6  | ListAvailableBooks shows only books that are not borrowed                         | OK     | –    |
| L7  | Menu: Add, Borrow, Return, List available, Back                                   | OK     | –    |
| S1  | Shape interface with Area() and Perimeter() (float64)                             | OK     | –    |
| S2  | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron          | OK     | –    |
| S3  | One []Shape loop prints type, area, perimeter with 2 decimals                     | OK     | –    |
| C1  | Employee interface with GetDetails() string                                       | OK     | –    |
| C2  | FullTimeEmployee and PartTimeEmployee both implement Employee                     | OK     | –    |
| C3  | Company keeps map[uint64]Employee; NewCompany() *Company                          | OK     | –    |
| C4  | AddEmployee refuses a duplicate ID                                                | OK     | –    |
| C5  | ListEmployees prints the details of every employee                                | OK     | –    |
| B1  | BankAccount has AccountNumber, HolderName, Balance (float64), a transaction slice | OK     | –    |
| B2  | Deposit refuses 0 and negative amounts                                            | OK     | –    |
| B3  | Withdraw refuses 0, negative and more than the balance                            | OK     | –    |
| B4  | GetBalance() returns the balance                                                  | OK     | –    |
| B5  | Only successful operations go into the history                                    | OK     | –    |
| B6  | Menu: Deposit, Withdraw, Balance, Transaction history, Back                       | OK     | –    |

### Fix before Sunday 23:59

Nothing found in class.

### Ping-pong cards I answered

| Card             | Req. | Topic                 | Result | My prediction                  | Did what A1 asks |
| ---------------- | ---- | --------------------- | ------ | ------------------------------ | ---------------- |
| x = append(x, …) | B5   | Slices and append     | ✓      | –                              | yes              |
| Same ID twice    | L3   | Errors and edge cases | ✓      | Book with ID %s already exists | yes              |

### Recall – my code from memory

| Question                                                                       | My answer                           | Result |
| ------------------------------------------------------------------------------ | ----------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | Transactions, type []string         | ✓      |
| The exact error message when you borrow a book that does not exist.            | Book with ID %s doesn't exist       | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | Deposit(), Withdraw(), GetBalance() | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | %T                                  | ✓      |
| Key type and value type of the map in Company.                                 | uint64, Employee                    | ✓      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint

My reviewer was Zhannur, and all four official checks passed successfully. She said that `ListAvailableBooks` was a clear method name, but the variable name `result` was not clear enough. After the checkpoint, I changed variable names in `shapes/shapes.go` from `result` to `area` and `perimeter`. I also used `semiPerimeter` and `areaSquared` in the `Triangle.Area()` method to make  code more understandable. I didn't change the logic of the program, and I committed these changes to Git.

