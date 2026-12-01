# Java Banking POC (Spring Boot + React)

Two Spring Boot services and a React UI.

| Part | Port | Role |
|------|------|------|
| `system1` | 8081 | `POST /transaction`: validates input, routes only cards starting with `4` to System 2 |
| `system2` | 8082 | `POST /process`: card lookup, PIN check (SHA-256), balance update. Also `/api/*` for the UI. H2 in-memory DB |
| `frontend` | 5173 | React (Vite) UI. Proxies `/transaction` to System 1 and `/api` to System 2 |

## Setup
Needs Java 17+, Maven 3.9+, Node 18+.

```bash
# terminal 1
cd system2 && mvn spring-boot:run
# terminal 2
cd system1 && mvn spring-boot:run
# terminal 3
cd frontend && npm install && npm run dev
```
Start System 2 first. Data resets on every restart (in-memory DB).

## Demo data
| User | Password | Role | Card | PIN | Balance |
|------|----------|------|------|-----|---------|
| admin | admin123 | Super Admin | n/a | n/a | n/a |
| alice | alice123 | Customer | 4111111111111111 | 1234 | 1000.00 |
| bob | bob123 | Customer | 4222222222222222 | 4321 | 500.00 |

## UI access
Open http://localhost:5173 and log in.
- **Super Admin**: table of all transactions (successful and declined).
- **Customer**: balance, own transactions, top-up form (card number, PIN, amount).

## Example API requests (System 1)
```bash
# Successful withdrawal
curl -s -X POST localhost:8081/transaction -H 'Content-Type: application/json' \
  -d '{"card_number":"4111111111111111","pin":"1234","amount":100,"type":"withdraw"}'

# Successful top-up
curl -s -X POST localhost:8081/transaction -H 'Content-Type: application/json' \
  -d '{"card_number":"4111111111111111","pin":"1234","amount":250,"type":"topup"}'

# Wrong PIN -> 422 {"status":"DECLINED","reason":"Invalid PIN",...}
curl -s -X POST localhost:8081/transaction -H 'Content-Type: application/json' \
  -d '{"card_number":"4111111111111111","pin":"0000","amount":10,"type":"withdraw"}'

# Unknown card -> "Invalid card"
curl -s -X POST localhost:8081/transaction -H 'Content-Type: application/json' \
  -d '{"card_number":"4999999999999999","pin":"1234","amount":10,"type":"withdraw"}'

# Insufficient balance
curl -s -X POST localhost:8081/transaction -H 'Content-Type: application/json' \
  -d '{"card_number":"4111111111111111","pin":"1234","amount":999999,"type":"withdraw"}'

# Unsupported range -> 422 "Card range not supported"
curl -s -X POST localhost:8081/transaction -H 'Content-Type: application/json' \
  -d '{"card_number":"5111111111111111","pin":"1234","amount":10,"type":"withdraw"}'

# Missing field / bad amount / bad type -> 400
curl -s -X POST localhost:8081/transaction -H 'Content-Type: application/json' \
  -d '{"card_number":"4111111111111111","amount":10,"type":"withdraw"}'
```
Admin API: `curl -u admin:admin123 localhost:8082/api/admin/transactions`

## Tests
```bash
cd system1 && mvn test   # validation, routing by card range (System 2 mocked)
cd system2 && mvn test   # withdraw/top-up, invalid card/PIN, low balance, hashing, role access
```
Covers every case in the brief except the two UI checks, which are manual:
1. Log in as `admin`, so all transactions show.
2. Log in as `alice`, so only her transactions and balance show, and a top-up updates both.

## Security notes
- **PINs**: stored as `SHA-256(random salt + PIN)`, compared in constant time. Never stored or logged in clear.
- **Cards**: card number stored AES-256-GCM encrypted. A keyed HMAC-SHA256 hash is used for lookup. Only the last 4 digits appear in logs and the UI.
- **System 2 `/process`** requires the shared `X-Internal-Key` header (set by System 1).
- **UI**: HTTP Basic auth with roles (ADMIN / CUSTOMER), BCrypt passwords. `/api/admin/**` is admin only.
- Withdrawals and top-ups lock the card row (`PESSIMISTIC_WRITE`) so concurrent requests can't corrupt the balance.

## Assumptions and limits
- Keys and secrets are in `application.properties` for the POC. Use env vars or a vault for real use.
- Requests declined by System 1 itself (validation, unsupported range) are returned to the caller but not stored, so the admin UI lists only transactions that reached System 2.
- Customer top-up asks for card number and PIN, as the brief's `/transaction` API requires.
