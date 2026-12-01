# Problem 2: Reference solution, step by step

Code: [`solution/server.go`](solution/server.go) · Tests: [`conformance/conformance.go`](conformance/conformance.go)

## Step 1: Validate what does not need shared state

Before taking any lock, reject requests that are wrong on their own:

1. Missing `Idempotency-Key` → `400`.
2. Body is not valid JSON, has unknown fields, or is larger than 1 MB → `400`.
   (`http.MaxBytesReader` + `DisallowUnknownFields`.)
3. `amount_cents <= 0` or `from == to` → `400`.

Doing this outside the lock keeps the critical section short.

## Step 2: One critical section for check + transfer + store

This is the key decision. Everything that reads or changes shared state for a
transfer happens inside **one** `mu.Lock()` … `mu.Unlock()`:

```go
func (s *server) apply(key string, req transferRequest) (...) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 1. Seen this key?   -> replay (200) or reject (422)
	// 2. Accounts exist?  -> 404
	// 3. Enough money?    -> 409
	// 4. Move money, create transfer, store result under the key
}
```

Why it must be one section: if "is the key new?" and "store the key" are in
different sections, two requests with the same key can both see "new" before
either stores it, and the money moves twice. The race detector cannot find
this bug, because every map access *is* locked. It is a **logic race**
(check-then-act), not a data race.

## Step 3: Remember the request, not just the result

The stored value keeps the original request. On a repeat key:

- same request → return the stored result with `200`;
- different request → `422`, because the client is reusing a key by mistake.

`transferRequest` is a struct of comparable fields, so `prev.request != req`
is a full comparison.

## Step 4: Do not store failures

Results are stored only after a successful transfer. A `409 insufficient
funds` leaves the key unused, so the client can fix the request and retry with
the same key. (This is a design choice; it is stated in the problem.)

## Step 5: Copy the input map

`NewServer` copies `balances`. Otherwise the caller could change balances
behind the server's back, without the lock.

## Trade-offs

| Choice | Benefit | Cost |
|---|---|---|
| One global mutex | Simple and obviously correct | All transfers wait for each other. Fine in memory; a real service would use database transactions with a unique constraint on the key. |
| Keys stored forever | Simple | Memory grows. A real service would expire keys after, for example, 24 hours. |

## Complexity

Each request is O(1) map work inside the lock.
