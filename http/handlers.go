package http

import (
	"bank/user"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	// "vendor/golang.org/x/net/idna"
)

type HTTPHandlers struct {
	repo *user.Repository
}

func NewHTTPHandlers(repo *user.Repository) *HTTPHandlers {
	return &HTTPHandlers{
		repo: repo,
	}
}


// /accounts
// POST
// info: JSON in HTTP request body
func (h *HTTPHandlers) HandleCreateAccount(w http.ResponseWriter, r *http.Request)  {
	var accountDTO AccountDTO
	if err := json.NewDecoder(r.Body).Decode(&accountDTO); err != nil {
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time: time.Now(),
		}

		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}

	if err := accountDTO.ValidateForCreateAccount(); err != nil {
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time: time.Now(),
		}

		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}

	account := user.NewAccount(accountDTO.FullName)
	h.repo.AddAccount(&account)

	b, err := json.MarshalIndent(account, "", "    ")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusCreated)
	if _, err := w.Write(b); err != nil {
		fmt.Println("failed to write http response:", err)
		return
	}
}

// /accounts/{id}
// GET
// info: pattern
func (h *HTTPHandlers) HandleGetAccount(w http.ResponseWriter, r *http.Request)  {
	idStr := mux.Vars(r)["id"]

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	account, err := h.repo.GetAccountByID(id)
	if err != nil {
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time: time.Now(),
		}

		if errors.Is(err, user.ErrAccountNotFound) {
			http.Error(w, errDTO.ToString(), http.StatusNotFound)
		} else {
			http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
		}

		return
	}

	b, err := json.MarshalIndent(account, "", "	 ")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("failed to write http response:", err)
		return
	}
}

// /accounts
// GET
// info: -
func (h *HTTPHandlers) HandleGetAllAccounts(w http.ResponseWriter, r *http.Request)  {
	accounts := h.repo.ListAccounts()

	b, err := json.MarshalIndent(accounts, "", "    ")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("failed to write http response:", err)
		return
	}
}

// /accounts/{id}/deposit
// POST
// info: JSON in HTTP request body
func (h *HTTPHandlers) HandleDeposit(w http.ResponseWriter, r *http.Request)  {
	idStr := mux.Vars(r)["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	
	var dto TransactionDTO
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}

		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}

	if err := dto.ValidateForTransaction(); err != nil {
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}

		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}

	account, err := h.repo.GetAccountByID(id)
	if err != nil {
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time: time.Now(),
		}

		if errors.Is(err, user.ErrAccountNotFound) {
			http.Error(w, errDTO.ToString(), http.StatusNotFound)
		} else {
			http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
		}

		return
	}

	h.repo.Deposit(id, dto.Amount)

	transaction := user.NewTransaction(id, "deposit", dto.Amount)
	h.repo.AddTransaction(id, transaction)

	b, err := json.MarshalIndent(account, "", "    ")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("failed to write http response:", err)
		return
	}
}

// /accounts/{id}/withdraw
// POST
// info: JSON in HTTP request body
func (h *HTTPHandlers) HandleWithdraw(w http.ResponseWriter, r *http.Request)  {
	idStr := mux.Vars(r)["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	
	var dto TransactionDTO
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}

		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}

	if err := dto.ValidateForTransaction(); err != nil {
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}

		http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		return
	}

	account, err := h.repo.GetAccountByID(id)
	if err != nil {
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time: time.Now(),
		}

		if errors.Is(err, user.ErrAccountNotFound) {
			http.Error(w, errDTO.ToString(), http.StatusNotFound)
		} else {
			http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
		}

		return
	}

	err = h.repo.Withdraw(id, dto.Amount)
	if err != nil {
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time: time.Now(),
		}

		if errors.Is(err, user.ErrBalanceBelowZero) {
			http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		} else {
			http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
		}

		return
	}


	transaction := user.NewTransaction(id, "withdraw", dto.Amount)
	h.repo.AddTransaction(id, transaction)

	b, err := json.MarshalIndent(account, "", "    ")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("failed to write http response:", err)
		return
	}
}

// /accounts/{id}/transactions
// GET
// info: pattern
func (h *HTTPHandlers) HandleGetTransactions(w http.ResponseWriter, r *http.Request)  {
	idStr := mux.Vars(r)["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	account, err := h.repo.GetAccountByID(id)
	if err != nil {
		errDTO := ErrorDTO{
			Message: err.Error(),
			Time: time.Now(),
		}

		if errors.Is(err, user.ErrAccountNotFound) {
			http.Error(w, errDTO.ToString(), http.StatusNotFound)
		} else {
			http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
		}

		return
	}

	listTransactions := h.repo.ListTransactions(id)
	response := TransactionsResponseDTO{
		Count: len(listTransactions),
		Balance: account.Balance,
		Transactions: listTransactions,
	}

	b, err := json.MarshalIndent(response, "", "    ")
	if err != nil {
		panic(err)
	}

	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("failed to write http response:", err)
		return
	}
}