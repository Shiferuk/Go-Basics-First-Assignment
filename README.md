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
├── main.go             top-level menu: 1 Library, 2 Shapes, 3 Company, 4 Bank, 0 Exit
├── library/library.go  package library – Library Management System
├── shapes/shape.go     package shapes  – Shapes & Interfaces
├── company/            package company – Employee Management System (in progress)
├── bank/               package bank    – Bank Account Simulation (in progress)
├── README.md           this file
├── DECISIONS.md        answers to the design questions
└── AI_USAGE.md         which AI tools were used and for what
```

## Progress

- [x] Exercise 1 – Library: `Book`, `Library`, `AddBook`, `BorrowBook`, `ReturnBook`, `ListAvailableBooks`, menu
- [x] Exercise 2 – Shapes: `Shape` interface, `Rectangle`, `Circle`, `Square`, `Triangle`
- [x] Top-level menu in `main.go` (one shared `bufio.Scanner` for all menus)
- [x] Exercise 3 – Company: `Employee` interface, `FullTimeEmployee`, `PartTimeEmployee`, `Company`, `AddEmployee`, `ListEmployees`
- [ ] Exercise 4 – Bank
