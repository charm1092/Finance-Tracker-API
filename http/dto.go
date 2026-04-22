package http

import (
	"bank/user"
	"encoding/json"
	"errors"
	"time"
)

type TransactionDTO struct {
	// AccountId int
	Type string
	Amount float64
}

type TransactionsResponseDTO struct {
	Count int
	Balance float64
	Transactions []user.Transaction
}

type AccountDTO struct {
	FullName string `json:"full_name"`
}

type ErrorDTO struct {
	Message string
	Time    time.Time
}

func (a AccountDTO) ValidateForCreateAccount() error {
	if a.FullName == "" {
		return errors.New("fullname is empty")
	}

	return nil
}

func (t TransactionDTO) ValidateForTransaction() error {
	if t.Type == "" {
		return errors.New("type of transaction is empty")
	}
	if t.Amount < 0 {
		return errors.New("Amount of buy may not be below zero")
	}

	return nil
}

func (e ErrorDTO) ToString() string {
	b, err := json.MarshalIndent(e, "", "    ")
	if err != nil {
		panic(err)
	}

	return string(b)
}