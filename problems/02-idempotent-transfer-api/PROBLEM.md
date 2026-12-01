# Problem 2: Idempotent money-transfer API

**Area:** REST APIs, concurrency · **Difficulty:** medium–hard · **Language:** Go (standard library only)

## Background

Mobile clients retry requests when the network drops. If a transfer request is
sent twice, the money must move **once**. Clients send an `Idempotency-Key`
header so the server can recognize a retry.

## Task

Write an `http.Handler` with an in-memory store:

```go
func NewServer(balances map[string]int64) http.Handler
```

`balances` is the starting balance of each account, in cents.

### `POST /transfers`

Headers: `Idempotency-Key` (required), `Content-Type: application/json`

```json
{"from": "alice", "to": "bob", "amount_cents": 2500}
```

| Situation | Status | Body |
|---|---|---|
| New key, transfer done | `201` | `{"id": "t1", "from": "alice", "to": "bob", "amount_cents": 2500}` |
| Same key and same body as an earlier request | `200` | the **same** body as the first response; no money moves |
| Same key, **different** body | `422` | `{"error": "idempotency key reused with a different request"}` |
| Header missing | `400` | `{"error": "missing Idempotency-Key header"}` |
| Invalid JSON, `amount_cents <= 0`, or `from == to` | `400` | `{"error": "..."}` |
| Unknown account | `404` | `{"error": "account not found"}` |
| Not enough money | `409` | `{"error": "insufficient funds"}` |

Failed requests (4xx) are **not** stored, so the client can fix the request and
retry with the same key.

### `GET /accounts/{id}`

`200` with `{"id": "alice", "balance_cents": 7500}`, or `404`.

## Requirements

1. Safe for **concurrent** requests: `go test -race` must report nothing.
2. If the same key arrives **at the same time** on several connections, the
   transfer happens exactly once.
3. Money is never created or destroyed: the total of all balances stays the same.
4. Standard library only.

## Why this problem is a good test for an AI model

Models usually get the happy path and the validation right. The hard part is
the **check-then-act** race: "is this key new?" and "store the result" must be
one atomic step together with the balance update. That bug never shows up in
simple sequential tests.
