package models

import "time"

type CardStatus string

const (
	StatusActive  CardStatus = "ACTIVE"
	StatusBlocked CardStatus = "BLOCKED"
)

type Card struct {
	CardNumber string     `json:"cardNumber"`
	CardHolder string     `json:"cardHolder"`
	PINHash    string     `json:"-"` // Never expose PIN hash in JSON
	Balance    float64    `json:"balance"`
	Status     CardStatus `json:"status"`
}

type TransactionType string

const (
	TypeWithdraw TransactionType = "withdraw"
	TypeTopup    TransactionType = "topup"
)

type TransactionStatus string

const (
	TransactionSuccess TransactionStatus = "SUCCESS"
	TransactionFailed  TransactionStatus = "FAILED"
)

type Transaction struct {
	TransactionID string            `json:"transactionId"`
	CardNumber    string            `json:"cardNumber"`
	Type          TransactionType   `json:"type"`
	Amount        float64           `json:"amount"`
	Status        TransactionStatus `json:"status"`
	Timestamp     time.Time         `json:"timestamp"`
}

type TransactionRequest struct {
	CardNumber string  `json:"cardNumber"`
	PIN        string  `json:"pin"`
	Type       string  `json:"type"`
	Amount     float64 `json:"amount"`
}

type TransactionResponse struct {
	Status   TransactionStatus `json:"status"`
	RespCode string            `json:"respCode"`
	Balance  float64           `json:"balance,omitempty"`
	Message  string            `json:"message,omitempty"`
}
