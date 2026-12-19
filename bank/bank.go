package bank
import (
"errors"
"fmt"
)
type BankAccount struct {
AccountNumber string
HolderName    string
Balance       float64
transactions  []string
}
func NewBankAccount(accountNumber, holderName string) *BankAccount {
return &BankAccount{
AccountNumber: accountNumber,
HolderName:    holderName,
Balance:       0,
transactions:  make([]string, 0),
}
}
func (a *BankAccount) Deposit(amount float64) error {
if amount <= 0 {
return errors.New("amount must be greater than 0")
}
a.Balance += amount
a.transactions = append(a.transactions, fmt.Sprintf("DEPOSIT %.2f", amount))
return nil
}
func (a *BankAccount) Withdraw(amount float64) error {
if amount <= 0 {
return errors.New("amount must be greater than 0")
}
if amount > a.Balance {
return errors.New("insufficient funds")
}
a.Balance -= amount
a.transactions = append(a.transactions, fmt.Sprintf("WITHDRAW %.2f", amount))
return nil
}
func (a *BankAccount) GetBalance() float64 {
return a.Balance
}
func (a *BankAccount) Transactions() []string {
out := make([]string, len(a.transactions))
copy(out, a.transactions)
return out
}
