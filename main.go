package main

import (
	"fmt"
	"rest/book"
	"rest/http"
)

func main() {
	books := book.NewList()
	httpHandlers := http.NewHTTPHandlers(books)
	httpServer := http.NewHTTPServer(httpHandlers)
	if err := httpServer.StartServer(); err != nil {
		fmt.Println("failed to start server:", err)
	}
}
