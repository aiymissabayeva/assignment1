package bank

import (
	"fmt"
	"math"
)

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []string
}

func (b *BankAccount) Deposit(amount float64) error {
	if amount <= 0 || math.IsNaN(amount) || math.IsInf(amount, 0) {
		return fmt.Errorf("invalid amount")
	}
	b.Balance += amount
	message := fmt.Sprintf("Deposit: %.2f", amount)
	b.Transactions = append(b.Transactions, message)
	return nil
}

func (b *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 || math.IsNaN(amount) || math.IsInf(amount, 0) {
		return fmt.Errorf("invalid amount")
	}
	if amount > b.Balance {
		return fmt.Errorf("insufficient balance")
	}
	b.Balance -= amount
	message := fmt.Sprintf("Withdraw: %.2f", amount)
	b.Transactions = append(b.Transactions, message)
	return nil
}

func (b *BankAccount) GetBalance() float64 {
	return b.Balance
}
