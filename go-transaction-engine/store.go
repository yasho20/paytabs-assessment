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

// Store is the in-memory "database": a map of cards and a transaction log.
// A single mutex makes each transaction atomic (no lost updates on balance).
type Store struct {
	mu    sync.Mutex
	cards map[string]*Card
	txns  map[string][]Transaction // keyed by card number
}

func NewStore(cards []Card) *Store {
	s := &Store{cards: make(map[string]*Card), txns: make(map[string][]Transaction)}
	for i := range cards {
		c := cards[i]
		s.cards[c.CardNumber] = &c
	}
	return s
}

// hashPIN returns the hex SHA-256 of the PIN.
func hashPIN(pin string) string {
	sum := sha256.Sum256([]byte(pin))
	return hex.EncodeToString(sum[:])
}

func newTxnID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return "TXN-" + hex.EncodeToString(b)
}

func fail(code, msg string) Response {
	return Response{Status: "FAILED", RespCode: code, Message: msg}
}

// record appends to the history. Caller must hold s.mu.
func (s *Store) record(req TransactionRequest, status, code string) {
	s.txns[req.CardNumber] = append(s.txns[req.CardNumber], Transaction{
		TransactionID: newTxnID(),
		CardNumber:    req.CardNumber,
		Type:          req.Type,
		Amount:        req.Amount,
		Status:        status,
		RespCode:      code,
		Timestamp:     time.Now().UTC(),
	})
}

// Process validates and applies a transaction. Every outcome is logged.
func (s *Store) Process(req TransactionRequest) Response {
	s.mu.Lock()
	defer s.mu.Unlock()

	resp := s.process(req)
	status := "FAILED"
	if resp.RespCode == RespSuccess {
		status = "SUCCESS"
	}
	s.record(req, status, resp.RespCode)
	return resp
}

func (s *Store) process(req TransactionRequest) Response {
	// 1. Request format
	if req.CardNumber == "" || req.Pin == "" || req.Type == "" {
		return fail(RespFormatError, "cardNumber, pin and type are required")
	}
	if req.Type != "withdraw" && req.Type != "topup" {
		return fail(RespFormatError, "type must be 'withdraw' or 'topup'")
	}
	if req.Amount <= 0 {
		return fail(RespFormatError, "amount must be greater than 0")
	}

	// 2. Card must exist and be ACTIVE
	card, ok := s.cards[req.CardNumber]
	if !ok {
		return fail(RespInvalidCard, "Invalid card")
	}
	if card.Status != StatusActive {
		return fail(RespCardBlocked, "Card is blocked")
	}

	// 3. PIN: hash the input and compare hashes only (constant time).
	inHash := hashPIN(req.Pin)
	if subtle.ConstantTimeCompare([]byte(inHash), []byte(card.PinHash)) != 1 {
		return fail(RespInvalidPIN, "Invalid PIN")
	}

	// 4. Apply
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
	return Response{Status: "SUCCESS", RespCode: RespSuccess, Balance: &bal}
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
