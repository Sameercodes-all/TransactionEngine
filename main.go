package main

import (
	"fmt"
	"log"
	"net/http"
	"transaction-engine/handlers"
	"transaction-engine/models"
	"transaction-engine/store"
	"transaction-engine/utils"
)

func main() {
	// Initialize store
	s := store.NewMemoryStore()

	// Seed data
	seedData(s)

	// Initialize handlers
	h := handlers.NewAPIHandler(s)

	// Routes
	http.HandleFunc("/api/transaction", h.HandleTransaction)
	http.HandleFunc("/api/card/balance/", h.HandleGetBalance)
	http.HandleFunc("/api/card/transactions/", h.HandleGetHistory)

	// Start server
	port := "8080"
	fmt.Printf("Server starting on port %s...\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func seedData(s *store.MemoryStore) {
	// Example card:
	// Card Number: 4123456789012345
	// Name: John Doe
	// PIN Hash: SHA256("1234")
	// Balance: 1000
	// Status: ACTIVE
	card1 := &models.Card{
		CardNumber: "4123456789012345",
		CardHolder: "John Doe",
		PINHash:    utils.HashPIN("1234"),
		Balance:    1000,
		Status:     models.StatusActive,
	}
	s.AddCard(card1)

	card2 := &models.Card{
		CardNumber: "5123456789012345",
		CardHolder: "Jane Smith",
		PINHash:    utils.HashPIN("5678"),
		Balance:    500,
		Status:     models.StatusActive,
	}
	s.AddCard(card2)

	card3 := &models.Card{
		CardNumber: "6123456789012345",
		CardHolder: "Blocked User",
		PINHash:    utils.HashPIN("0000"),
		Balance:    100,
		Status:     models.StatusBlocked,
	}
	s.AddCard(card3)

	fmt.Println("Seed data loaded successfully.")
}
