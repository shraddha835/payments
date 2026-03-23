package main

import (
	"encoding/json"
	"net/http"
	"time"
	"github.com/google/uuid"
)

type TransactionRequest struct {
	CardNumber string  `json:"cardNumber"`
	Pin        string  `json:"pin"`
	Type       string  `json:"type"`
	Amount     float64 `json:"amount"`
}

type TransactionResponse struct {
	Status  string  `json:"status"`
	RespCode string `json:"respCode"`
	Balance float64 `json:"balance,omitempty"`
	Message string  `json:"message,omitempty"`
}

func transactionHandler(w http.ResponseWriter, r *http.Request) {
	var req TransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(TransactionResponse{Status: "FAILED", RespCode: "98", Message: "Invalid request"})
		return
	}

	store.mu.Lock()
	defer store.mu.Unlock()
	card, ok := store.Cards[req.CardNumber]
	if !ok || card.Status != ACTIVE {
		json.NewEncoder(w).Encode(TransactionResponse{Status: "FAILED", RespCode: "05", Message: "Invalid card"})
		logTransaction(req, "FAILED")
		return
	}
	if HashPIN(req.Pin) != card.PinHash {
		json.NewEncoder(w).Encode(TransactionResponse{Status: "FAILED", RespCode: "06", Message: "Invalid PIN"})
		logTransaction(req, "FAILED")
		return
	}
	if req.Type != string(Withdraw) && req.Type != string(Topup) {
		json.NewEncoder(w).Encode(TransactionResponse{Status: "FAILED", RespCode: "97", Message: "Invalid transaction type"})
		logTransaction(req, "FAILED")
		return
	}
	if req.Amount <= 0 {
		json.NewEncoder(w).Encode(TransactionResponse{Status: "FAILED", RespCode: "96", Message: "Invalid amount"})
		logTransaction(req, "FAILED")
		return
	}
	if req.Type == string(Withdraw) {
		if card.Balance < req.Amount {
			json.NewEncoder(w).Encode(TransactionResponse{Status: "FAILED", RespCode: "99", Message: "Insufficient balance"})
			logTransaction(req, "FAILED")
			return
		}
		card.Balance -= req.Amount
	} else if req.Type == string(Topup) {
		card.Balance += req.Amount
	}
	logTransaction(req, "SUCCESS")
	json.NewEncoder(w).Encode(TransactionResponse{Status: "SUCCESS", RespCode: "00", Balance: card.Balance})
}

func logTransaction(req TransactionRequest, status string) {
	t := &Transaction{
		TransactionID: uuid.New().String(),
		CardNumber:    req.CardNumber,
		Type:          TransactionType(req.Type),
		Amount:        req.Amount,
		Status:        TransactionStatus(status),
		Timestamp:     time.Now(),
	}
	store.Transactions[req.CardNumber] = append(store.Transactions[req.CardNumber], t)
}

func balanceHandler(w http.ResponseWriter, r *http.Request) {
	cardNumber := r.URL.Path[len("/api/card/balance/"):]
	store.mu.RLock()
	defer store.mu.RUnlock()
	card, ok := store.Cards[cardNumber]
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Card not found"})
		return
	}
	json.NewEncoder(w).Encode(map[string]interface{}{"balance": card.Balance})
}

func transactionsHandler(w http.ResponseWriter, r *http.Request) {
	cardNumber := r.URL.Path[len("/api/card/transactions/"):]
	store.mu.RLock()
	defer store.mu.RUnlock()
	history, ok := store.Transactions[cardNumber]
	if !ok {
		json.NewEncoder(w).Encode([]Transaction{})
		return
	}
	json.NewEncoder(w).Encode(history)
}
