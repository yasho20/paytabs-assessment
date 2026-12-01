package main

import "time"

// CardStatus is the lifecycle state of a card.
type CardStatus string

const (
	StatusActive  CardStatus = "ACTIVE"
	StatusBlocked CardStatus = "BLOCKED"
)

// Card is the in-memory card record. Only the SHA-256 hash of the PIN is kept.
type Card struct {
	CardNumber string
	CardHolder string
	PinHash    string // hex-encoded SHA-256(pin)
	Balance    int64  // whole currency units
	Status     CardStatus
}

// Transaction is one entry in the transaction history.
// Note: there is intentionally no PIN field, so a PIN can never be logged.
type Transaction struct {
	TransactionID string    `json:"transactionId"`
	CardNumber    string    `json:"cardNumber"`
	Type          string    `json:"type"`
	Amount        int64     `json:"amount"`
	Status        string    `json:"status"` // SUCCESS / FAILED
	RespCode      string    `json:"respCode"`
	Timestamp     time.Time `json:"timestamp"`
}

// TransactionRequest is the body of POST /api/transaction.
type TransactionRequest struct {
	CardNumber string `json:"cardNumber"`
	Pin        string `json:"pin"`
	Type       string `json:"type"`
	Amount     int64  `json:"amount"`
}

// Response is the API response envelope.
type Response struct {
	Status   string `json:"status"`
	RespCode string `json:"respCode"`
	Message  string `json:"message,omitempty"`
	Balance  *int64 `json:"balance,omitempty"`
}

// Response codes.
const (
	RespSuccess      = "00"
	RespInvalidCard  = "05"
	RespInvalidPIN   = "06"
	RespFormatError  = "30"
	RespCardBlocked  = "62"
	RespInsufficient = "99"
)
