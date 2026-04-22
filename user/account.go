package user

import (
	// "math/rand"
)

type Account struct {
	Id int
	FullName string
	Balance float64
}

func NewAccount(fullName string) Account {
	return Account{
		FullName: fullName,
		Balance: 0.0,
	}
}