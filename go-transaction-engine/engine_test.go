package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

const (
	johnCard    = "4123456789012345"
	blockedCard = "4555555555554444"
)

func do(t *testing.T, h http.Handler, method, path, body string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("bad JSON response %q: %v", rec.Body.String(), err)
	}
	return rec.Code, out
}

func txBody(card, pin, typ string, amount int64) string {
	b, _ := json.Marshal(TransactionRequest{CardNumber: card, Pin: pin, Type: typ, Amount: amount})
	return string(b)
}

func TestTransactions(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		wantHTTP int
		wantCode string
		wantBal  any // nil = no balance expected
		wantMsg  string
	}{
		{"withdraw ok", txBody(johnCard, "1234", "withdraw", 200), 200, "00", float64(800), ""},
		{"topup ok", txBody(johnCard, "1234", "topup", 500), 200, "00", float64(1500), ""},
		{"invalid card", txBody("4000000000000000", "1234", "withdraw", 10), 404, "05", nil, "Invalid card"},
		{"invalid pin", txBody(johnCard, "9999", "withdraw", 10), 401, "06", nil, "Invalid PIN"},
		{"insufficient balance", txBody(johnCard, "1234", "withdraw", 5000), 422, "99", nil, "Insufficient balance"},
		{"blocked card", txBody(blockedCard, "0000", "withdraw", 10), 403, "62", nil, "Card is blocked"},
		{"bad type", txBody(johnCard, "1234", "refund", 10), 400, "30", nil, ""},
		{"zero amount", txBody(johnCard, "1234", "withdraw", 0), 400, "30", nil, ""},
		{"negative amount", txBody(johnCard, "1234", "topup", -5), 400, "30", nil, ""},
		{"missing pin", `{"cardNumber":"` + johnCard + `","type":"withdraw","amount":10}`, 400, "30", nil, ""},
		{"missing amount", `{"cardNumber":"` + johnCard + `","pin":"1234","type":"withdraw"}`, 400, "30", nil, ""},
		{"malformed json", `{not json`, 400, "30", nil, ""},
		{"unknown field", `{"cardNumber":"x","pin":"1","type":"topup","amount":1,"extra":1}`, 400, "30", nil, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newRouter(NewStore(seedCards())) // fresh state per case
			code, out := do(t, h, "POST", "/api/transaction", tc.body)
			if code != tc.wantHTTP {
				t.Errorf("HTTP = %d, want %d (%v)", code, tc.wantHTTP, out)
			}
			if out["respCode"] != tc.wantCode {
				t.Errorf("respCode = %v, want %s", out["respCode"], tc.wantCode)
			}
			if tc.wantBal != nil && out["balance"] != tc.wantBal {
				t.Errorf("balance = %v, want %v", out["balance"], tc.wantBal)
			}
			if tc.wantMsg != "" && out["message"] != tc.wantMsg {
				t.Errorf("message = %v, want %q", out["message"], tc.wantMsg)
			}
		})
	}
}

func TestFailedTransactionDoesNotChangeBalance(t *testing.T) {
	h := newRouter(NewStore(seedCards()))
	do(t, h, "POST", "/api/transaction", txBody(johnCard, "0000", "withdraw", 100))
	do(t, h, "POST", "/api/transaction", txBody(johnCard, "1234", "withdraw", 99999))
	_, out := do(t, h, "GET", "/api/card/balance/"+johnCard, "")
	if out["balance"] != float64(1000) {
		t.Errorf("balance = %v, want 1000", out["balance"])
	}
}

func TestBalanceEndpoint(t *testing.T) {
	h := newRouter(NewStore(seedCards()))
	code, out := do(t, h, "GET", "/api/card/balance/"+johnCard, "")
	if code != 200 || out["balance"] != float64(1000) {
		t.Errorf("got %d %v", code, out)
	}
	code, out = do(t, h, "GET", "/api/card/balance/4000000000000000", "")
	if code != 404 || out["respCode"] != "05" {
		t.Errorf("unknown card: got %d %v", code, out)
	}
}

func TestHistoryLogsSuccessAndFailureWithoutPIN(t *testing.T) {
	h := newRouter(NewStore(seedCards()))
	do(t, h, "POST", "/api/transaction", txBody(johnCard, "1234", "withdraw", 200))
	do(t, h, "POST", "/api/transaction", txBody(johnCard, "7777", "withdraw", 50))
	do(t, h, "POST", "/api/transaction", txBody(johnCard, "1234", "withdraw", 99999))

	req := httptest.NewRequest("GET", "/api/card/transactions/"+johnCard, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	raw := rec.Body.String()

	var out struct {
		Transactions []Transaction `json:"transactions"`
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Transactions) != 3 {
		t.Fatalf("got %d transactions, want 3", len(out.Transactions))
	}
	want := []string{"SUCCESS", "FAILED", "FAILED"}
	for i, tx := range out.Transactions {
		if tx.Status != want[i] || tx.TransactionID == "" || tx.Timestamp.IsZero() || tx.CardNumber != "************2345" {
			t.Errorf("txn %d malformed: %+v", i, tx)
		}
	}
	for _, pin := range []string{"1234", "7777", "pin"} {
		if strings.Contains(strings.ToLower(raw), "\""+pin+"\"") || strings.Contains(raw, "\"pin\"") {
			t.Errorf("history response leaks PIN data: %s", raw)
		}
	}

	code, _ := do(t, h, "GET", "/api/card/transactions/4000000000000000", "")
	if code != 404 {
		t.Errorf("unknown card history: got %d, want 404", code)
	}
}

func TestPINStoredOnlyAsHash(t *testing.T) {
	for _, c := range seedCards() {
		if len(c.PinHash) != 64 {
			t.Errorf("%s: PinHash is not a SHA-256 hex digest", c.CardNumber)
		}
	}
	if hashPIN("1234") != seedCards()[0].PinHash {
		t.Error("seed hash does not match SHA256(\"1234\")")
	}
}

func TestMaskPath(t *testing.T) {
	got := maskPath("/api/card/balance/4123456789012345")
	if got != "/api/card/balance/************2345" {
		t.Errorf("maskPath = %s", got)
	}
}

func TestRejectsTrailingJSON(t *testing.T) {
	h := newRouter(NewStore(seedCards()))

	body := txBody(johnCard, "1234", "withdraw", 10) +
		` {"extra":"data"}`

	code, out := do(t, h, "POST", "/api/transaction", body)

	if code != 400 || out["respCode"] != "30" {
		t.Errorf("got %d %v, want HTTP 400 and code 30", code, out)
	}
}

func TestConcurrentWithdrawalsAreAtomic(t *testing.T) {
	s := NewStore(seedCards())
	var wg sync.WaitGroup
	var mu sync.Mutex
	ok := 0
	for i := 0; i < 200; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := s.Process(TransactionRequest{CardNumber: johnCard, Pin: "1234", Type: "withdraw", Amount: 10})
			if r.RespCode == RespSuccess {
				mu.Lock()
				ok++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	bal, _ := s.Balance(johnCard)
	if ok != 100 || bal != 0 {
		t.Errorf("successes=%d balance=%d, want 100 and 0", ok, bal)
	}
}
