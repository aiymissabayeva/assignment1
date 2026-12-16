package bank

import (
	"fmt"
)

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []string
}

func (b *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("invalid amount")
	}
	b.Balance += amount
	return nil
}

func (b *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("invalid amount")
	}
	if amount > b.Balance {
		return fmt.Errorf("insufficient balance")
	}
	b.Balance -= amount
	return nil
}

func (b *BankAccount) GetBalance() float64 {
	return b.Balance
}
