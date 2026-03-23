package main

import (
	"log"
	"net/http"
	"fmt"
)

func main() {
	log.Println("Starting Payment Processing Engine...")

	// Add a sample card
	store.Cards["4123456789012345"] = &Card{
		CardNumber: "4123456789012345",
		CardHolder: "John Doe",
		PinHash:    HashPIN("1234"),
		Balance:    1000,
		Status:     ACTIVE,
	}

	http.HandleFunc("/api/transaction", transactionHandler)
	http.HandleFunc("/api/card/balance/", balanceHandler)
	http.HandleFunc("/api/card/transactions/", transactionsHandler)

	fmt.Println("Server running on http://localhost:8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}
