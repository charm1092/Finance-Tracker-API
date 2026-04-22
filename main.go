package main

import (
	"bank/http"
	"bank/user"
	"fmt"
)

func main()  {
	repo := user.NewRepository()
	httpHandlers := http.NewHTTPHandlers(repo)
	httpServer := http.NewHTTPServer(httpHandlers)

	if err := httpServer.StartServer(); err != nil {
		fmt.Println("failed to start http server:", err)
	}
}