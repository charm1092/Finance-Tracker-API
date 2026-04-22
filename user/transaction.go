package user

import "time"

// id = типу транкзации
type Transaction struct {
	AccountId int
	Type string
	Amount float64
	CreatedAt time.Time
}

func NewTransaction(accountId int, typeTransaction string, amount float64) Transaction {
	return Transaction{
		AccountId: accountId,
		Type: typeTransaction,
		Amount: amount,
		CreatedAt: time.Now(),
	}
}