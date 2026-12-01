// Package ai_response holds the response under evaluation for Problem 2.
// It contains deliberate bugs. Do not use it.
package ai_response

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

type TransferRequest struct {
	From        string `json:"from"`
	To          string `json:"to"`
	AmountCents int64  `json:"amount_cents"`
}

type Transfer struct {
	ID          string `json:"id"`
	From        string `json:"from"`
	To          string `json:"to"`
	AmountCents int64  `json:"amount_cents"`
}

type Server struct {
	mu        sync.Mutex
	balances  map[string]int64
	processed map[string]Transfer
	counter   int
}

func NewServer(balances map[string]int64) http.Handler {
	s := &Server{balances: balances, processed: make(map[string]Transfer)}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /transfers", s.handleTransfer)
	mux.HandleFunc("GET /accounts/{id}", s.handleAccount)
	return mux
}

func (s *Server) handleTransfer(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Idempotency-Key")
	if key == "" {
		respond(w, http.StatusBadRequest, map[string]string{"error": "missing Idempotency-Key header"})
		return
	}

	var req TransferRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	if req.AmountCents <= 0 || req.From == req.To {
		respond(w, http.StatusBadRequest, map[string]string{"error": "invalid transfer"})
		return
	}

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
	fromBalance, ok1 := s.balances[req.From]
	_, ok2 := s.balances[req.To]
	if !ok1 || !ok2 {
		s.mu.Unlock()
		respond(w, http.StatusNotFound, map[string]string{"error": "account not found"})
		return
	}
	if fromBalance < req.AmountCents {
		s.mu.Unlock()
		respond(w, http.StatusConflict, map[string]string{"error": "insufficient funds"})
		return
	}
	s.balances[req.From] -= req.AmountCents
	s.balances[req.To] += req.AmountCents
	s.counter++
	t := Transfer{ID: fmt.Sprintf("t%d", s.counter), From: req.From, To: req.To, AmountCents: req.AmountCents}
	s.mu.Unlock()

	// Save result for idempotency
	s.mu.Lock()
	s.processed[key] = t
	s.mu.Unlock()

	respond(w, http.StatusCreated, t)
}

func (s *Server) handleAccount(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	s.mu.Lock()
	balance, ok := s.balances[id]
	s.mu.Unlock()
	if !ok {
		respond(w, http.StatusNotFound, map[string]string{"error": "account not found"})
		return
	}
	respond(w, http.StatusOK, map[string]any{"id": id, "balance_cents": balance})
}

func respond(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
