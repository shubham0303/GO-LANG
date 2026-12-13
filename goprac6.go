package main

import (
	"errors"
	"fmt"
)

// Define a structure for the bank account
type BankAccount struct {
	AccountHolder string
	Balance       float64
}

// Deposit money using a pointer receiver
func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return errors.New("deposit amount must be greater than zero")
	}

	a.Balance += amount
	return nil
}

// Withdraw money using a pointer receiver
func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return errors.New("withdrawal amount must be greater than zero")
	}

	if amount > a.Balance {
		return errors.New("insufficient balance")
	}

	a.Balance -= amount
	return nil
}

// Display account details
func (a *BankAccount) DisplayBalance() {
	fmt.Printf("Account Holder: %s\n", a.AccountHolder)
	fmt.Printf("Current Balance: Rs. %.2f\n", a.Balance)
}

func main() {
	// Create a bank account
	account := BankAccount{
		AccountHolder: "Shubham Shedge",
		Balance:       8000,
	}

	fmt.Println("Initial Account Details:")
	account.DisplayBalance()

	// Deposit money
	fmt.Println("\nDepositing Rs. 2000...")
	if err := account.Deposit(2000); err != nil {
		fmt.Println("Error:", err)
	} else {
		account.DisplayBalance()
	}

	// Withdraw money
	fmt.Println("\nWithdrawing Rs. 1500...")
	if err := account.Withdraw(1500); err != nil {
		fmt.Println("Error:", err)
	} else {
		account.DisplayBalance()
	}

	// Try to withdraw more money than available
	fmt.Println("\nWithdrawing Rs. 10000...")
	if err := account.Withdraw(10000); err != nil {
		fmt.Println("Transaction failed:", err)
	}

	// Display final balance
	fmt.Println("\nFinal Account Details:")
	account.DisplayBalance()
}