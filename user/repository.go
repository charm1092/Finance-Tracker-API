package user

import (
	"math/rand"
	"sync"
)

type Repository struct {
	accounts map[int]*Account
	transactions map[int][]Transaction
	// ID int
	mtx sync.RWMutex
}

func createID() int {
	id := rand.Intn(1000)
	return id
}

func NewRepository() *Repository {
	return &Repository{
		accounts: make(map[int]*Account),
		transactions: make(map[int][]Transaction),
	}
}

func (r *Repository) AddAccount(account *Account)  {
	r.mtx.Lock()
	defer r.mtx.Unlock()


	account.Id = createID()

	r.accounts[account.Id] = account
}

func (r *Repository) GetAccountByID(id int) (*Account, error) {
	r.mtx.RLock()
	defer r.mtx.RUnlock()

	account, ok := r.accounts[id]

	if !ok {
		return &Account{}, ErrAccountNotFound
	}

	return account, nil
}

// пополнение счета
func (r *Repository) Deposit(id int, amount float64) error {
	r.mtx.Lock()
	defer r.mtx.Unlock()

	account, ok := r.accounts[id]
	if !ok {
		return ErrAccountNotFound
	}
	account.Balance += amount
	return nil
}

// списание с счета
func (r *Repository) Withdraw(id int, amount float64) error {
	r.mtx.Lock()
	defer r.mtx.Unlock()

	acc, ok := r.accounts[id]
	if !ok {
		return ErrAccountNotFound
	}

	if acc.Balance-amount < 0 {
		return ErrBalanceBelowZero
	}

	acc.Balance -= amount
	return nil
}

func (r *Repository) ListAccounts() map[int]*Account {
	r.mtx.RLock()
	defer r.mtx.RUnlock()

	tmp := make(map[int]*Account, len(r.accounts))

	for k, v := range r.accounts {
		tmp[k] = v
	}

	return tmp
}

func (r *Repository) AddTransaction(accountId int, t Transaction) {
	r.mtx.Lock()
	defer r.mtx.Unlock()

	r.transactions[accountId] = append(r.transactions[accountId], t)
}

func (r *Repository) ListTransactions(accountId int) []Transaction {
	r.mtx.RLock()
	defer r.mtx.RUnlock()

	transactions := r.transactions[accountId]

	tmp := make([]Transaction, len(transactions))
	copy(tmp, transactions)

	return tmp
}