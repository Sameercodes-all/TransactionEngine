package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"
	"transaction-engine/models"
	"transaction-engine/store"
	"transaction-engine/utils"

	"github.com/google/uuid"
)

type APIHandler struct {
	Store *store.MemoryStore
}

func NewAPIHandler(s *store.MemoryStore) *APIHandler {
	return &APIHandler{Store: s}
}

func (h *APIHandler) HandleTransaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.TransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendResponse(w, models.TransactionFailed, "05", "Invalid request body", 0)
		return
	}

	// Validation: Amount must be greater than 0
	if req.Amount <= 0 {
		h.sendResponse(w, models.TransactionFailed, "05", "Amount must be greater than 0", 0)
		return
	}

	// Validation: Allowed Transaction types – withdraw, topup
	txType := models.TransactionType(strings.ToLower(req.Type))
	if txType != models.TypeWithdraw && txType != models.TypeTopup {
		h.sendResponse(w, models.TransactionFailed, "05", "Invalid transaction type", 0)
		return
	}

	// Validation: Card must exist
	card, ok := h.Store.GetCard(req.CardNumber)
	if !ok {
		h.logTransaction(req.CardNumber, txType, req.Amount, models.TransactionFailed)
		h.sendResponse(w, models.TransactionFailed, "05", "Invalid card", 0)
		return
	}

	// Validation: Card must be ACTIVE
	if card.Status != models.StatusActive {
		h.logTransaction(req.CardNumber, txType, req.Amount, models.TransactionFailed)
		h.sendResponse(w, models.TransactionFailed, "05", "Card is not active", 0)
		return
	}

	// Validation: PIN check
	if !utils.ComparePIN(req.PIN, card.PINHash) {
		h.logTransaction(req.CardNumber, txType, req.Amount, models.TransactionFailed)
		h.sendResponse(w, models.TransactionFailed, "06", "Invalid PIN", 0)
		return
	}

	var newBalance float64
	if txType == models.TypeWithdraw {
		if card.Balance < req.Amount {
			h.logTransaction(req.CardNumber, txType, req.Amount, models.TransactionFailed)
			h.sendResponse(w, models.TransactionFailed, "99", "Insufficient balance", card.Balance)
			return
		}
		newBalance = card.Balance - req.Amount
	} else {
		newBalance = card.Balance + req.Amount
	}

	// Update balance and log success
	if err := h.Store.UpdateCardBalance(req.CardNumber, newBalance); err != nil {
		h.sendResponse(w, models.TransactionFailed, "05", "Internal error", card.Balance)
		return
	}

	h.logTransaction(req.CardNumber, txType, req.Amount, models.TransactionSuccess)
	h.sendResponse(w, models.TransactionSuccess, "00", "", newBalance)
}

func (h *APIHandler) HandleGetBalance(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract cardNumber from path
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 5 {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
		return
	}
	cardNumber := parts[len(parts)-1]

	card, ok := h.Store.GetCard(cardNumber)
	if !ok {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"message": "Card not found"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"cardNumber": card.CardNumber,
		"balance":    card.Balance,
		"status":     card.Status,
	})
}

func (h *APIHandler) HandleGetHistory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 5 {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
		return
	}
	cardNumber := parts[len(parts)-1]

	history := h.Store.GetTransactionsByCard(cardNumber)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(history)
}

func (h *APIHandler) sendResponse(w http.ResponseWriter, status models.TransactionStatus, respCode, message string, balance float64) {
	resp := models.TransactionResponse{
		Status:   status,
		RespCode: respCode,
		Message:  message,
		Balance:  balance,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *APIHandler) logTransaction(cardNumber string, txType models.TransactionType, amount float64, status models.TransactionStatus) {
	tx := models.Transaction{
		TransactionID: uuid.New().String(),
		CardNumber:    cardNumber,
		Type:          txType,
		Amount:        amount,
		Status:        status,
		Timestamp:     time.Now(),
	}
	h.Store.AddTransaction(tx)
}
