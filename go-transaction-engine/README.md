# Transaction Processing Engine (Go)

A simplified payment-switch authorization engine. Standard library only, in-memory storage, no external dependencies.

## Features
- `POST /api/transaction` – withdraw / topup with card, status and PIN validation
- `GET /api/card/balance/{cardNumber}` – current balance
- `GET /api/card/transactions/{cardNumber}` – transaction history (successes **and** failures)
- PINs stored as SHA-256 hashes only; compared in constant time; never logged
- Mutex-protected store so concurrent transactions can't corrupt balances
- Access log masks card numbers and never reads request bodies

## Requirements
Go 1.22+ (uses the 1.22 `ServeMux` method/path patterns).

## Setup & run
```bash
cd go-transaction-engine
go run .                # listens on :8080
# or choose a port
PORT=9090 go run .
# or build a binary
go build -o engine . && ./engine
```

## Run the tests
```bash
go test ./... -v
go test ./... -race     # race detector (needs cgo/gcc)
```

## Seed data
| Card number        | Holder       | Demo PIN | Balance | Status  |
|--------------------|--------------|----------|---------|---------|
| 4123456789012345   | John Doe     | 1234     | 1000    | ACTIVE  |
| 4987654321098765   | Jane Smith   | 4321     | 500     | ACTIVE  |
| 4555555555554444   | Blocked User | 0000     | 250     | BLOCKED |

Only the SHA-256 hashes live in the source (`main.go`); the demo PINs above are for testing only.
Amounts are whole currency units (integers).

## API examples (curl)

**Withdraw (success)**
```bash
curl -s -X POST http://localhost:8080/api/transaction \
  -H 'Content-Type: application/json' \
  -d '{"cardNumber":"4123456789012345","pin":"1234","type":"withdraw","amount":200}'
# {"status":"SUCCESS","respCode":"00","balance":800}
```

**Top-up**
```bash
curl -s -X POST http://localhost:8080/api/transaction \
  -H 'Content-Type: application/json' \
  -d '{"cardNumber":"4123456789012345","pin":"1234","type":"topup","amount":50}'
# {"status":"SUCCESS","respCode":"00","balance":850}
```

**Invalid card**
```bash
curl -s -X POST http://localhost:8080/api/transaction -H 'Content-Type: application/json' \
  -d '{"cardNumber":"4000000000000000","pin":"1234","type":"withdraw","amount":10}'
# {"status":"FAILED","respCode":"05","message":"Invalid card"}
```

**Invalid PIN**
```bash
curl -s -X POST http://localhost:8080/api/transaction -H 'Content-Type: application/json' \
  -d '{"cardNumber":"4123456789012345","pin":"0000","type":"withdraw","amount":10}'
# {"status":"FAILED","respCode":"06","message":"Invalid PIN"}
```

**Insufficient balance**
```bash
curl -s -X POST http://localhost:8080/api/transaction -H 'Content-Type: application/json' \
  -d '{"cardNumber":"4123456789012345","pin":"1234","type":"withdraw","amount":99999}'
# {"status":"FAILED","respCode":"99","message":"Insufficient balance"}
```

**Blocked card**
```bash
curl -s -X POST http://localhost:8080/api/transaction -H 'Content-Type: application/json' \
  -d '{"cardNumber":"4555555555554444","pin":"0000","type":"withdraw","amount":10}'
# {"status":"FAILED","respCode":"62","message":"Card is blocked"}
```

**Balance / history**
```bash
curl -s http://localhost:8080/api/card/balance/4123456789012345
# {"balance":850,"cardNumber":"4123456789012345","respCode":"00","status":"SUCCESS"}

curl -s http://localhost:8080/api/card/transactions/4123456789012345
```

## Windows PowerShell
PowerShell strips double quotes, so use `curl.exe` (not `curl`) and escape the quotes inside single quotes:

```powershell
# Withdraw
curl.exe -X POST http://localhost:8080/api/transaction -H "Content-Type: application/json" -d '{\"cardNumber\":\"4123456789012345\",\"pin\":\"1234\",\"type\":\"withdraw\",\"amount\":200}'

# Top-up
curl.exe -X POST http://localhost:8080/api/transaction -H "Content-Type: application/json" -d '{\"cardNumber\":\"4123456789012345\",\"pin\":\"1234\",\"type\":\"topup\",\"amount\":100}'

# Invalid PIN
curl.exe -X POST http://localhost:8080/api/transaction -H "Content-Type: application/json" -d '{\"cardNumber\":\"4123456789012345\",\"pin\":\"0000\",\"type\":\"withdraw\",\"amount\":10}'

# Balance and history
curl.exe http://localhost:8080/api/card/balance/4123456789012345
curl.exe http://localhost:8080/api/card/transactions/4123456789012345
```

# Automating testing:
go test ./... -v



Alternative that always works: put the JSON in a file (`body.json`) and run
`curl.exe -X POST http://localhost:8080/api/transaction -H "Content-Type: application/json" -d "@body.json"`

## Postman
Import `postman_collection.json` (uses a `baseUrl` variable, default `http://localhost:8080`).

## Response codes
| respCode | Meaning                          | HTTP |
|----------|----------------------------------|------|
| 00       | Success                          | 200  |
| 05       | Invalid card                     | 404  |
| 06       | Invalid PIN                      | 401  |
| 30       | Format error (bad/missing field, type, amount) | 400 |
| 62       | Card blocked                     | 403  |
| 99       | Insufficient balance             | 422  |

Validation order: request format → card exists → card ACTIVE → PIN → balance. Every attempt (success or failure) is recorded in the transaction history.

## Project layout
| File | Purpose |
|------|---------|
| `main.go` | Server start-up, graceful shutdown, seed cards |
| `models.go` | Card, Transaction, request/response types, response codes |
| `store.go` | In-memory store, PIN hashing, transaction logic |
| `handlers.go` | HTTP routes, JSON handling, access-log middleware |
| `engine_test.go` | Tests: every response code, history, no-PIN-leak, concurrency |

## Design notes & limitations
- **PIN hashing:** unsalted SHA-256 is what the assessment specifies. A 4-digit PIN has only 10,000 possibilities, so it is brute-forceable if the hashes leak. Real systems use PIN blocks (ISO 9564), HSMs and retry limits.
- **No retry lockout:** a production switch would block a card after N wrong PINs.
- **Balance/history endpoints are unauthenticated** (as specified); card numbers would need auth in production.
- **Money as integers:** avoids float rounding; a real system would use minor units (cents/fils).
- **Data is in memory:** restarting the server resets all cards and history.
