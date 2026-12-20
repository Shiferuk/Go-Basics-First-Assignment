# Assignment 1 – Go Basics

**Topics:** packages, structs, methods, interfaces, maps, slices and loops

## About

A console application written in Go. It is one Go module with four small packages. Each package models a simple domain: a library, geometric shapes, a company and a bank account. `main.go` shows a top-level menu where you choose which exercise to run.

## Requirements

- Go 1.27 or newer (see `go.mod`) – download from https://go.dev/dl/
- Git (to clone the repository)

Check that Go is installed:

```bash
go version
```

## Installation and running

```bash
git clone https://github.com/Shiferuk/Go-Basics-First-Assignment.git
cd Go-Basics-First-Assignment
go run .
```

Code checks:

```bash
gofmt -l .      # prints nothing if the code is formatted
go vet ./...    # prints nothing if there are no problems
```

## Main menu

```
=== Main menu ===
1. Library  2. Shapes  3. Company  4. Bank  0. Exit
>
```

Type the number of an exercise and press Enter. `0` in a sub-menu returns to the main menu, `0` in the main menu exits the program.

## Project structure

```
.
├── go.mod              module github.com/Shiferuk/assignment1
├── main.go             top-level menu (the only file with package main)
├── library/library.go  package library
├── shapes/shape.go     package shapes
├── company/EMS.go      package company
├── bank/bank.go        package bank
├── README.md           this file
├── DECISIONS.md        answers to the design questions
└── AI_USAGE.md         which AI tools were used and for what
```

## Packages and features

### 1. `library` – Library Management System

| ID | Implementation |
|----|----------------|
| L1 | `Book` struct: `ID`, `Title`, `Author`, `IsBorrowed` |
| L2 | `Library` stores books in `map[string]Book`; constructor `NewLibrary()` |
| L3 | `AddBook(b Book) error` – error if the ID already exists |
| L4 | `BorrowBook(id string) error` – error if not found or already borrowed |
| L5 | `ReturnBook(id string) error` – error if not found or not borrowed |
| L6 | `ListAvailableBooks() []Book` – only books that are not borrowed |
| L7 | `RunMenu` – Add, Borrow, Return, List available, Back |

### 2. `shapes` – Shapes & Interfaces

| ID | Implementation |
|----|----------------|
| S1 | `Shape` interface: `Area() float64`, `Perimeter() float64` |
| S2 | `Rectangle`, `Circle`, `Square`, `Triangle` (area by Heron's formula) |
| S3 | `Run` stores one of each shape in a `[]Shape` and prints type, area and perimeter with 2 decimals |

### 3. `company` – Employee Management System

| ID | Implementation |
|----|----------------|
| C1 | `Employee` interface: `GetDetails() string` |
| C2 | `FullTimeEmployee` (`ID`, `Name`, `MonthlySalary`) and `PartTimeEmployee` (`ID`, `Name`, `HourlyRate`, `HoursWorked`) |
| C3 | `Company` stores employees in `map[uint64]Employee`; constructor `NewCompany()` |
| C4 | `AddEmployee(id uint64, e Employee) error` – error if the ID already exists |
| C5 | `ListEmployees()` – prints details of every employee (sorted by ID) |

### 4. `bank` – Bank Account Simulation

| ID | Implementation |
|----|----------------|
| B1 | `BankAccount`: `AccountNumber`, `HolderName`, `Balance`, `Transactions []Transaction` |
| B2 | `Deposit(amount float64) error` – amount must be > 0 |
| B3 | `Withdraw(amount float64) error` – amount must be > 0 and not more than the balance |
| B4 | `GetBalance() float64` |
| B5 | every successful deposit/withdrawal is appended to `Transactions` |
| B6 | `RunMenu` – Deposit, Withdraw, Balance, Transaction history, Back |

## Sample sessions

### 1. Library

```
=== Library ===
1. Add book  2. Borrow  3. Return  4. List available  0. Back
> 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Book added.
> 1
ID: B1
Error: book with ID B1 already exists
> 2
ID: B7
Error: book B7 not found
> 2
ID: B1
Book borrowed.
> 2
ID: B1
Error: book B1 is already borrowed
> 4
No available books.
> 3
ID: B1
Book returned.
> 4
[B1] The Go Programming Language by Donovan
> 0
```

### 2. Shapes

```
=== Shapes ===
Rectangle   area: 12.00     perimeter: 14.00
Circle      area: 3.14      perimeter: 6.28
Square      area: 4.00      perimeter: 8.00
Triangle    area: 6.00      perimeter: 12.00
```

### 3. Company

```
=== Company ===
Error: employee with ID 2 already exists
Full-time | ID: 1 | Name: Aigerim | Monthly salary: 450000.00
Part-time | ID: 2 | Name: Daniyar | Hourly rate: 3000.00 | Hours: 40.0 | Pay: 120000.00
Full-time | ID: 3 | Name: Madina | Monthly salary: 520000.00
```

### 4. Bank

```
=== Bank (KZ001, Nurdaulet) ===
1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back
> 1
Amount: 0
Error: deposit amount must be greater than 0
> 1
Amount: 100
Deposited 100.00.
> 2
Amount: 500
Error: insufficient funds: balance is 100.00
> 2
Amount: 30
Withdrew 30.00.
> 3
Balance: 70.00
> 4
1. Deposit      100.00  balance after: 100.00
2. Withdraw      30.00  balance after: 70.00
> 0
```

## AI usage

See [AI_USAGE.md](AI_USAGE.md).
