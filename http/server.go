package http

import (
	"errors"
	"net/http"

	"github.com/gorilla/mux"
)

type HTTPServer struct {
	httpHandlers *HTTPHandlers
}

func NewHTTPServer(httpHandler *HTTPHandlers) *HTTPServer {
	return &HTTPServer{
		httpHandlers: httpHandler,
	}
}

func (s *HTTPServer) StartServer() error {
	router := mux.NewRouter()

	router.Path("/accounts").Methods("POST").HandlerFunc(s.httpHandlers.HandleCreateAccount)
	router.Path("/accounts/{id}").Methods("GET").HandlerFunc(s.httpHandlers.HandleGetAccount)
	router.Path("/accounts").Methods("GET").HandlerFunc(s.httpHandlers.HandleGetAllAccounts)
	router.Path("/accounts/{id}/deposit").Methods("POST").HandlerFunc(s.httpHandlers.HandleDeposit)
	router.Path("/accounts/{id}/withdraw").Methods("POST").HandlerFunc(s.httpHandlers.HandleWithdraw)
	router.Path("/accounts/{id}/transactions").Methods("GET").HandlerFunc(s.httpHandlers.HandleGetTransactions)

	if err := http.ListenAndServe(":9091", router); err != nil {
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}

		return err
	}

	return nil
}