package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
)

// httpStatus maps a response code to an HTTP status.
func httpStatus(code string) int {
	switch code {
	case RespSuccess:
		return http.StatusOK
	case RespInvalidCard:
		return http.StatusNotFound
	case RespInvalidPIN:
		return http.StatusUnauthorized
	case RespCardBlocked:
		return http.StatusForbidden
	case RespInsufficient:
		return http.StatusUnprocessableEntity
	default:
		return http.StatusBadRequest
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func maskCardNumber(number string) string {
	if len(number) <= 4 {
		return number
	}

	return strings.Repeat("*", len(number)-4) + number[len(number)-4:]
}

func newRouter(s *Store) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/transaction", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		var req TransactionRequest
		if err := dec.Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, fail(RespFormatError, "Invalid JSON body"))
			return
		}

		if err := dec.Decode(&struct{}{}); err != io.EOF {
			writeJSON(w, http.StatusBadRequest, fail(RespFormatError, "Invalid JSON body"))
			return
		}
		resp := s.Process(req)
		writeJSON(w, httpStatus(resp.RespCode), resp)
	})

	mux.HandleFunc("GET /api/card/balance/{cardNumber}", func(w http.ResponseWriter, r *http.Request) {
		bal, ok := s.Balance(r.PathValue("cardNumber"))
		if !ok {
			writeJSON(w, http.StatusNotFound, fail(RespInvalidCard, "Invalid card"))
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"status": "SUCCESS", "respCode": RespSuccess,
			"cardNumber": maskCardNumber(r.PathValue("cardNumber")),
			"balance":    bal,
		})
	})

	mux.HandleFunc("GET /api/card/transactions/{cardNumber}", func(w http.ResponseWriter, r *http.Request) {
		txns, ok := s.History(r.PathValue("cardNumber"))
		if !ok {
			writeJSON(w, http.StatusNotFound, fail(RespInvalidCard, "Invalid card"))
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"status": "SUCCESS", "respCode": RespSuccess,
			"cardNumber": maskCardNumber(r.PathValue("cardNumber")), "transactions": txns,
		})
	})

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "UP"})
	})

	return logging(mux)
}

// statusRecorder captures the status code for access logging.
type statusRecorder struct {
	http.ResponseWriter
	code int
}

func (r *statusRecorder) WriteHeader(c int) { r.code = c; r.ResponseWriter.WriteHeader(c) }

// logging writes one access-log line per request: method, masked path, status,
// duration. It never reads or logs the request body, so PINs cannot leak.
func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, code: http.StatusOK}
		next.ServeHTTP(rec, r)
		log.Printf("%s %s -> %d (%s)", r.Method, maskPath(r.URL.Path), rec.code, time.Since(start).Round(time.Microsecond))
	})
}

// maskPath hides all but the last 4 digits of a card number in /api/card/... paths.
func maskPath(p string) string {
	if !strings.HasPrefix(p, "/api/card/") {
		return p
	}
	i := strings.LastIndex(p, "/")
	num := p[i+1:]
	if len(num) > 4 {
		num = strings.Repeat("*", len(num)-4) + num[len(num)-4:]
	}
	return p[:i+1] + num
}
