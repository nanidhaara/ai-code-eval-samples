// Package solution is the reference answer for Problem 2 (idempotent transfers).
package solution

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
)

type transferRequest struct {
	From        string `json:"from"`
	To          string `json:"to"`
	AmountCents int64  `json:"amount_cents"`
}

type transfer struct {
	ID          string `json:"id"`
	From        string `json:"from"`
	To          string `json:"to"`
	AmountCents int64  `json:"amount_cents"`
}

// storedResult is what we remember for an idempotency key.
type storedResult struct {
	request transferRequest
	result  transfer
}

type server struct {
	mu       sync.Mutex // guards everything below
	balances map[string]int64
	byKey    map[string]storedResult
	nextID   int
}

var (
	errNotFound     = errors.New("account not found")
	errInsufficient = errors.New("insufficient funds")
	errKeyReused    = errors.New("idempotency key reused with a different request")
)

// NewServer returns the API handler. The balances map is copied.
func NewServer(balances map[string]int64) http.Handler {
	s := &server{balances: make(map[string]int64, len(balances)), byKey: map[string]storedResult{}}
	for k, v := range balances {
		s.balances[k] = v
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /transfers", s.createTransfer)
	mux.HandleFunc("GET /accounts/{id}", s.getAccount)
	return mux
}

func (s *server) createTransfer(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Idempotency-Key")
	if key == "" {
		writeError(w, http.StatusBadRequest, "missing Idempotency-Key header")
		return
	}

	var req transferRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	switch {
	case req.AmountCents <= 0:
		writeError(w, http.StatusBadRequest, "amount_cents must be positive")
		return
	case req.From == req.To:
		writeError(w, http.StatusBadRequest, "from and to must be different accounts")
		return
	}

	t, replay, err := s.apply(key, req)
	switch {
	case errors.Is(err, errKeyReused):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, errNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, errInsufficient):
		writeError(w, http.StatusConflict, err.Error())
	case replay:
		writeJSON(w, http.StatusOK, t)
	default:
		writeJSON(w, http.StatusCreated, t)
	}
}

// apply checks the key, moves the money and stores the result in ONE critical
// section, so two requests with the same key can never both move money.
func (s *server) apply(key string, req transferRequest) (t transfer, replay bool, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if prev, ok := s.byKey[key]; ok {
		if prev.request != req {
			return transfer{}, false, errKeyReused
		}
		return prev.result, true, nil
	}

	fromBal, okFrom := s.balances[req.From]
	_, okTo := s.balances[req.To]
	if !okFrom || !okTo {
		return transfer{}, false, errNotFound
	}
	if fromBal < req.AmountCents {
		return transfer{}, false, errInsufficient
	}

	s.balances[req.From] -= req.AmountCents
	s.balances[req.To] += req.AmountCents
	s.nextID++
	t = transfer{ID: fmt.Sprintf("t%d", s.nextID), From: req.From, To: req.To, AmountCents: req.AmountCents}
	s.byKey[key] = storedResult{request: req, result: t}
	return t, false, nil
}

func (s *server) getAccount(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	s.mu.Lock()
	bal, ok := s.balances[id]
	s.mu.Unlock()
	if !ok {
		writeError(w, http.StatusNotFound, errNotFound.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "balance_cents": bal})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
