package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/trobukan/alice/internal/server"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("rodando en el port: %s\n", port)
	if err := http.ListenAndServe(":"+port, server.New()); err != nil {
		fmt.Printf("Error: %v\n", err)
	}
}
