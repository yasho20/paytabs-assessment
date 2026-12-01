// Transaction Processing Engine: a simplified payment-switch authorization
// service using only the Go standard library and in-memory storage.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// seedCards returns the demo cards. Only SHA-256 hashes are stored in code;
// the demo PINs are listed in the README.
func seedCards() []Card {
	return []Card{
		{CardNumber: "4123456789012345", CardHolder: "John Doe",
			PinHash: "03ac674216f3e15c761ee1a5e255f067953623c8b388b4459e13f978d7c846f4", // SHA256("1234")
			Balance: 1000, Status: StatusActive},
		{CardNumber: "4987654321098765", CardHolder: "Jane Smith",
			PinHash: "fe2592b42a727e977f055947385b709cc82b16b9a87f88c6abf3900d65d0cdc3", // SHA256("4321")
			Balance: 500, Status: StatusActive},
		{CardNumber: "4555555555554444", CardHolder: "Blocked User",
			PinHash: "9af15b336e6a9619928537df30b2e6a2376569fcf9d7e773eccede65606529a0", // SHA256("0000")
			Balance: 250, Status: StatusBlocked},
	}
}

func main() {
	addr := ":8080"
	if p := os.Getenv("PORT"); p != "" {
		addr = ":" + p
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           newRouter(NewStore(seedCards())),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	log.Printf("transaction engine listening on %s", addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
