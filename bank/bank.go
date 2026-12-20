package bank

import (
	"bufio"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type Transaction struct {
	Type         string
	Amount       float64
	BalanceAfter float64
}

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []Transaction
}

func NewBankAccount(accountNumber, holderName string) *BankAccount {
	return &BankAccount{
		AccountNumber: accountNumber,
		HolderName:    holderName,
	}
}

func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return errors.New("deposit amount must be greater than 0")
	}
	a.Balance += amount
	a.Transactions = append(a.Transactions, Transaction{Type: "Deposit", Amount: amount, BalanceAfter: a.Balance})
	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return errors.New("withdrawal amount must be greater than 0")
	}
	if amount > a.Balance {
		return fmt.Errorf("insufficient funds: balance is %.2f", a.Balance)
	}
	a.Balance -= amount
	a.Transactions = append(a.Transactions, Transaction{Type: "Withdraw", Amount: amount, BalanceAfter: a.Balance})
	return nil
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}

func (a *BankAccount) RunMenu(scanner *bufio.Scanner) {
	for {
		fmt.Printf("\n=== Bank (%s, %s) ===\n", a.AccountNumber, a.HolderName)
		fmt.Println("1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back")
		fmt.Print("> ")

		if !scanner.Scan() {
			return
		}
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			amount, err := readAmount(scanner)
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}
			if err := a.Deposit(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Deposited %.2f.\n", amount)
			}

		case "2":
			amount, err := readAmount(scanner)
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}
			if err := a.Withdraw(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Withdrew %.2f.\n", amount)
			}

		case "3":
			fmt.Printf("Balance: %.2f\n", a.GetBalance())

		case "4":
			if len(a.Transactions) == 0 {
				fmt.Println("No transactions yet.")
				continue
			}
			for i, t := range a.Transactions {
				fmt.Printf("%d. %-8s %10.2f  balance after: %.2f\n", i+1, t.Type, t.Amount, t.BalanceAfter)
			}

		case "0":
			return

		default:
			fmt.Println("Invalid option.")
		}
	}
}

func readAmount(scanner *bufio.Scanner) (float64, error) {
	fmt.Print("Amount: ")
	if !scanner.Scan() {
		return 0, errors.New("no input")
	}
	amount, err := strconv.ParseFloat(strings.TrimSpace(scanner.Text()), 64)
	if err != nil {
		return 0, errors.New("amount must be a number")
	}
	return amount, nil
}
