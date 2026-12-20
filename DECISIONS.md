# Decision.md explanation

# Library keeps books in a map, and BankAccount keeps transactions in a slice. Why does each collection fit its job? What would get worse if you swapped them?
- Library is a `map[string]Book`, so it has no order like a slice. Using a map also helps the `BorrowBook`, `ReturnBook`, and `AddBook` functions because they don't have to scan the entire list to find an ID. Also, if we swapped them, the output from BankAccount would be displayed in a random order.

# Name one of your methods that must have a pointer receiver. What exactly goes wrong with a value receiver, and how did you check it?
- `func (a *BankAccount) Deposit(amount float64)` updates the balance and adds a transaction, so it needs a pointer. If the receiver were value `(a BankAccount)`, the method would receive a copy: the copy would be updated, but the actual balance would remain unchanged.

# Company keeps two kinds of employees in one map. How does ListEmployees print the right details for each kind without knowing the concrete type? 
- Company save data about employees as interface. `FullTimeEmployee` and `PartTimeEmployee` implement their own `GetDetails()` method. `ListEmployees` simply calls `e.GetDetails()` for each one.

# Change request (describe, do not implement): the library must list available books in the order they were added. What do you change in your types and methods, and why? 
- I would add slice, like `order []string` in Library. Then when we use AddBook func have to `l.order = append(l.order, book.ID)`. `ListAvailableBooks` returns unselected books from `l.Books` in `l.order`. The map is used for fast lookups, while the slice provides the order in which items were added.

# Checkpoint: what did your reviewer find, and what did you change after it (or why did you change nothing)? 
-
