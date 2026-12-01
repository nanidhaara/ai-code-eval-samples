# Response under evaluation

> **Note:** This is a sample response written for this exercise to show the
> kind of mistake AI models often make on this problem. It is not output
> copied from a specific model. The full code is in `server.go` in this folder.

---

Here's a thread-safe implementation using Go 1.22's routing patterns and a
mutex to protect shared state.

**Key points:**

1. **Idempotency:** Before processing, we check the `processed` map. If the
   key exists, we return the stored transfer with `200 OK`, so retries never
   move money twice.
2. **Thread safety:** Every access to `balances` and `processed` is protected
   by `s.mu`, so the handler is safe for concurrent use and passes
   `go test -race`.
3. **Validation:** We return `400` for a missing header, bad JSON, a
   non-positive amount or a transfer to the same account; `404` for unknown
   accounts; and `409` for insufficient funds.
4. **Failed requests are not stored**, so clients can retry with the same key.

```go
// Check if we've already processed this request
s.mu.Lock()
existing, found := s.processed[key]
s.mu.Unlock()
if found {
	respond(w, http.StatusOK, existing)
	return
}

// Perform the transfer
s.mu.Lock()
// ... check accounts and balance, move the money ...
s.mu.Unlock()

// Save result for idempotency
s.mu.Lock()
s.processed[key] = t
s.mu.Unlock()
```

Locking in small sections like this keeps lock contention low.
