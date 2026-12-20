# Decision.md explanation

# Library keeps books in a map, and BankAccount keeps transactions in a slice. Why does each collection fit its job? What would get worse if you swapped them?
- Library is a `map[string]Book`, so it has no order like a slice. Using a map also helps the `BorrowBook`, `ReturnBook`, and `AddBook` functions because they don't have to scan the entire list to find an ID. Also, if we swapped them, the output from BankAccount would be displayed in a random order.

# Name one of your methods that must have a pointer receiver. What exactly goes wrong with a value receiver, and how did you check it?
- `func (a *BankAccount) Deposit(amount float64)` updates the balance and adds a transaction, so it needs a pointer. If the receiver were value `(a BankAccount)`, the method would receive a copy: the copy would be updated, but the actual balance would remain unchanged.

# Company keeps two kinds of employees in one map. How does ListEmployees print the right details for each kind without knowing the concrete type? 
- Company save data about employees as interface. `FullTimeEmployee` and `PartTimeEmployee` implement their own `GetDetails()` method. `ListEmployees` simply calls `e.GetDetails()` for each one.

# Change request (describe, do not implement): the library must list available books in the order they were added. What do you change in your types and methods, and why? 
- I would add slice, like `order []string` in Library. Then when we use AddBook func have to `l.order = append(l.order, book.ID)`. `ListAvailableBooks` returns unselected books from `l.Books` in `l.order`. The map is used for fast lookups, while the slice provides the order in which items were added.

## Checkpoint – week 2 practice, 20.12.2026

Nurdaulet, SE-2516. On my own (no partner): I wrote my answers first and checked them against my own code.

### Summary

- Ping-pong: answered 6 card(s) (✓ 5, ~ 1, ✗ 0), in writing.
- Bug forecast (on my own): 2 of 3 symptoms forecast right.
- Change race: Employees in order – 3/3 tests in 17:00.
- Recall: 5 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note                                                                                                               |
| --- | -------------------- | ------ | ------------------------------------------------------------------------------------------------------------------ |
| 1   | go run, menu, go vet | Passed | Ran go run ., opened Library, Shapes, Company and Bank, exited with 0. Ran go vet ./..., and the output was empty. |
| 2   | Library errors       | Passed | Added B1 twice and got "book with ID B1 already exists". Borrowed X9 and got a "not found" error.                  |
| 3   | Shapes 3-4-5         | Passed | Ran Shapes. The 3-4-5 triangle printed area 6.00 and perimeter 12.00.                                              |
| 4   | Bank edge cases      | Passed | Deposit 0 was refused. Deposited 100, and withdrawing 150 was refused. History shows only the deposit of 100.      |

- The clearest name, and why: ListAvailableBooks, because it says exactly what it returns.
- The least clear name, and why: l as the receiver name in Library: it is short and doesn't say much, lib would be clearer.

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

| Card                          | Req. | Topic                 | Result | My prediction or written answer                                                                                                                                                                                                                                                                                                                                                                                                                          | Did what A1 asks |
| ----------------------------- | ---- | --------------------- | ------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------- |
| x = append(x, …)              | B5   | Slices and append     | ✓      | In bank.go in Deposit method, a transaction is added using the line `a.Transactions = append(a.Transactions, t)`. If i remove the assignment, `go build` returns the error "append(a.Transactions, Transaction{…}) (value of type []Transaction) is not used" `append` does not modify the old slice but returns a new one, sometimes with a new array inside. Therefore, the result must be written back, otherwise, the transaction will not be saved. | –                |
| Same ID twice                 | L3   | Errors and edge cases | ✓      | book with ID B1 already exists                                                                                                                                                                                                                                                                                                                                                                                                                           | –                |
| Same employee twice           | C4   | Maps                  | ✓      | employee with ID 1 already exists                                                                                                                                                                                                                                                                                                                                                                                                                        | –                |
| Overdraft                     | B3   | Errors and edge cases | ✓      | Error: insufficient funds: balance is 100.00                                                                                                                                                                                                                                                                                                                                                                                                             | –                |
| Same list twice?              | L6   | Maps                  | ✓      | the order is not predictable. It can be B3, B1, B4, B2 or any other order. After 3 runs the order was different. This happens because books are stored in a map[string]Book, and ListAvailableBooks loops over it with range. Go does not keep any order in a map and makes the iteration order random on purpose.                                                                                                                                       | –                |
| The star that does not matter | L3   | Pointer receivers     | ~      | Adding and listing still worked, and both books were shown. This is because Library stores books in a map[string]Book, and a map is a reference type. When AddBook gets a copy of Library, the copy still points to the same map, so the new book goes into the real map.                                                                                                                                                                                | –                |

### Bug forecast – on my own

| Bug                    | My forecast                                                                                                                                                                                                                                       | What I saw                                                                                                                                                                                                                                              | Result |
| ---------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| Friendly overdraft     | In menu 4 (Bank), Withdraw will allow taking up to 100 more than the balance. For example, deposit 100 and withdraw 150: it will succeed instead of giving "insufficient funds", and the balance becomes -50.00. The history will show 2 entries. | The program compiled and go vet showed no errors. In Bank, after depositing 100, withdrawing 150 succeeded. The balance became -50.00, and the history showed 2 entries. So the bug is invisible to the compiler and go vet, and only testing shows it. | ✓      |
| Borrowed but not saved | In menu 4 (Bank), Withdraw will allow taking up to 100 more than the balance. For example, deposit 100 and withdraw 150: it will succeed instead of giving "insufficient funds", and the balance becomes -50.00. The history will show 2 entries. | It compiled and go vet was clean. After borrowing B1, it still appeared in List available, and borrowing it again worked with no error. Because the map stores Book values and not pointers, changing b only changes a copy.                            | ~      |
| Wrong door             | In the main menu, choosing 2 will open Company instead of Shapes, and choosing 3 will show Shapes instead of Company. Nothing else changes.                                                                                                       | It compiled and go vet was clean. Option 2 showed the employees and option 3 showed the shapes. The compiler cannot catch this bug, because both calls are valid code, and only running the menu shows it.                                              | ✓      |

### Recall – my code from memory

| Question                                                                       | My answer                                                                                                                                                                | Result |
| ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | Transactions []Transaction                                                                                                                                               | ✓      |
| The exact error message when you borrow a book that does not exist.            | book with ID X9 not found. Точный текст смотри в BorrowBook, в fmt.Errorf.                                                                                               | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | Deposit, Withdraw and GetBalance (and GetTransactionHistory), all with (a *BankAccount).                                                                                 | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | The loop calls shapes.Run(), which prints each shape's name with its area and perimeter using %.2f. Если в коде через %T, напиши: "with %T, which prints the type name". | ✓      |
| Key type and value type of the map in Company.                                 | Key uint64, value Employee (interface): map[uint64]Employee.                                                                                                             | ✓      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint

(Write it here after you fix things, then commit.)
