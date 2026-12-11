package main

import (
	"log"
	"net/http"

	"github.com/its-bzak/payment-ledger/internal/ledger"
)

func main() {
	mux := ledger.Routes()
	log.Println("Starting server on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
