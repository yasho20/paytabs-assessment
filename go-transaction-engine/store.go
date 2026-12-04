package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"math"
	"sync"
	"time"
)

// Store is the in-memory database containing cards and transaction history.
// A single mutex ensures transactions are processed atomically.
type Store struct {
	mu    sync.Mutex
	cards map[string]*Card
	txns  map[string][]Transaction
}

// NewStore initializes the in-memory store.
func NewStore(cards []Card) *Store {
	s := &Store{
		cards: make(map[string]*Card),
		txns:  make(map[string][]Transaction),
	}

	for i := range cards {
		c := cards[i]
		s.cards[c.CardNumber] = &c
	}

	return s
}

// hashPIN returns the hexadecimal SHA-256 hash of the PIN.
func hashPIN(pin string) string {
	sum := sha256.Sum256([]byte(pin))
	return hex.EncodeToString(sum[:])
}

// newTxnID generates a transaction ID using cryptographically secure randomness.
func newTxnID() (string, error) {
	b := make([]byte, 8)

	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return "TXN-" + hex.EncodeToString(b), nil
}

// fail creates a failed transaction response.
func fail(code, msg string) Response {
	return Response{
		Status:   "FAILED",
		RespCode: code,
		Message:  msg,
	}
}

// record appends a transaction to history.
// Caller must hold s.mu.
func (s *Store) record(req TransactionRequest, txnID, status, code string) error {
	s.txns[req.CardNumber] = append(s.txns[req.CardNumber], Transaction{
		TransactionID: txnID,
		CardNumber:    maskCardNumber(req.CardNumber),
		Type:          req.Type,
		Amount:        req.Amount,
		Status:        status,
		RespCode:      code,
		Timestamp:     time.Now().UTC(),
	})

	return nil
}

// Process validates and applies a transaction.
// Every outcome is logged.
func (s *Store) Process(req TransactionRequest) Response {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Generate the transaction ID before modifying the balance.
	txnID, err := newTxnID()
	if err != nil {
		return fail(RespFormatError, "Unable to generate transaction ID")
	}

	// Process the transaction.
	resp := s.process(req)

	status := "FAILED"
	if resp.RespCode == RespSuccess {
		status = "SUCCESS"
	}

	// Record the transaction using the generated ID.
	if err := s.record(req, txnID, status, resp.RespCode); err != nil {
		return fail(RespFormatError, "Unable to record transaction")
	}

	return resp
}

// process validates the request and applies the transaction.
func (s *Store) process(req TransactionRequest) Response {

	// 1. Validate request fields.
	if req.CardNumber == "" || req.Pin == "" || req.Type == "" {
		return fail(RespFormatError, "cardNumber, pin and type are required")
	}

	if req.Type != "withdraw" && req.Type != "topup" {
		return fail(RespFormatError, "type must be 'withdraw' or 'topup'")
	}

	if req.Amount <= 0 {
		return fail(RespFormatError, "amount must be greater than 0")
	}

	// 2. Check whether the card exists and is active.
	card, ok := s.cards[req.CardNumber]
	if !ok {
		return fail(RespInvalidCard, "Invalid card")
	}

	if card.Status != StatusActive {
		return fail(RespCardBlocked, "Card is blocked")
	}

	// 3. Validate PIN using constant-time comparison.
	inHash := hashPIN(req.Pin)

	if subtle.ConstantTimeCompare(
		[]byte(inHash),
		[]byte(card.PinHash),
	) != 1 {
		return fail(RespInvalidPIN, "Invalid PIN")
	}

	// 4. Process withdrawal or top-up.
	switch req.Type {

	case "withdraw":
		if card.Balance < req.Amount {
			return fail(RespInsufficient, "Insufficient balance")
		}

		card.Balance -= req.Amount

	case "topup":
		if card.Balance > math.MaxInt64-req.Amount {
			return fail(RespFormatError, "amount too large")
		}

		card.Balance += req.Amount
	}

	bal := card.Balance

	return Response{
		Status:   "SUCCESS",
		RespCode: RespSuccess,
		Balance:  &bal,
	}
}

// Balance returns the card balance and whether the card exists.
func (s *Store) Balance(cardNumber string) (int64, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	c, ok := s.cards[cardNumber]
	if !ok {
		return 0, false
	}

	return c.Balance, true
}

// History returns a copy of the card's transactions (oldest first).
func (s *Store) History(cardNumber string) ([]Transaction, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.cards[cardNumber]; !ok {
		return nil, false
	}

	out := make([]Transaction, len(s.txns[cardNumber]))
	copy(out, s.txns[cardNumber])

	return out, true
}
