// Package conformance holds the tests every answer to Problem 2 must pass.
// The reference solution and the AI response both run these same tests.
package conformance

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// NewServerFunc builds the handler under test.
type NewServerFunc func(map[string]int64) http.Handler

func start() map[string]int64 { return map[string]int64{"alice": 10000, "bob": 500, "carol": 0} }

// Run runs every test case against servers made by newServer.
func Run(t *testing.T, newServer NewServerFunc) {
	cases := []struct {
		name string
		fn   func(*testing.T, NewServerFunc)
	}{
		{"HappyPath", testHappyPath},
		{"RetryReturnsSameResultAndMovesMoneyOnce", testRetry},
		{"KeyReusedWithDifferentBody", testKeyReused},
		{"Validation", testValidation},
		{"FailedRequestIsNotStored", testFailedNotStored},
		{"ConcurrentSameKeyMovesMoneyOnce", testConcurrentSameKey},
		{"ConcurrentDifferentKeysKeepTotal", testConcurrentDifferentKeys},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { tc.fn(t, newServer) })
	}
}

func post(h http.Handler, key, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/transfers", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func balance(t *testing.T, h http.Handler, id string) int64 {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/accounts/"+id, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /accounts/%s = %d", id, rec.Code)
	}
	var out struct {
		Balance int64 `json:"balance_cents"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out.Balance
}

func wantStatus(t *testing.T, rec *httptest.ResponseRecorder, want int) {
	t.Helper()
	if rec.Code != want {
		t.Fatalf("status = %d, body %s; want %d", rec.Code, rec.Body.String(), want)
	}
}

const aliceToBob = `{"from":"alice","to":"bob","amount_cents":2500}`

func testHappyPath(t *testing.T, newServer NewServerFunc) {
	h := newServer(start())
	rec := post(h, "k1", aliceToBob)
	wantStatus(t, rec, http.StatusCreated)
	if balance(t, h, "alice") != 7500 || balance(t, h, "bob") != 3000 {
		t.Fatalf("balances after transfer: alice=%d bob=%d", balance(t, h, "alice"), balance(t, h, "bob"))
	}
}

func testRetry(t *testing.T, newServer NewServerFunc) {
	h := newServer(start())
	first := post(h, "k1", aliceToBob)
	wantStatus(t, first, http.StatusCreated)
	second := post(h, "k1", aliceToBob)
	wantStatus(t, second, http.StatusOK)
	if first.Body.String() != second.Body.String() {
		t.Fatalf("retry body differs:\n first  %s\n second %s", first.Body, second.Body)
	}
	if got := balance(t, h, "alice"); got != 7500 {
		t.Fatalf("alice = %d after retry; want 7500 (money moved twice?)", got)
	}
}

func testKeyReused(t *testing.T, newServer NewServerFunc) {
	h := newServer(start())
	wantStatus(t, post(h, "k1", aliceToBob), http.StatusCreated)
	wantStatus(t, post(h, "k1", `{"from":"alice","to":"bob","amount_cents":9999}`), http.StatusUnprocessableEntity)
	if got := balance(t, h, "alice"); got != 7500 {
		t.Fatalf("alice = %d; want 7500", got)
	}
}

func testValidation(t *testing.T, newServer NewServerFunc) {
	h := newServer(start())
	cases := []struct {
		key, body string
		want      int
	}{
		{"", aliceToBob, http.StatusBadRequest},
		{"v1", `not json`, http.StatusBadRequest},
		{"v2", `{"from":"alice","to":"bob","amount_cents":0}`, http.StatusBadRequest},
		{"v3", `{"from":"alice","to":"bob","amount_cents":-5}`, http.StatusBadRequest},
		{"v4", `{"from":"alice","to":"alice","amount_cents":5}`, http.StatusBadRequest},
		{"v5", `{"from":"alice","to":"zed","amount_cents":5}`, http.StatusNotFound},
		{"v6", `{"from":"carol","to":"bob","amount_cents":1}`, http.StatusConflict},
	}
	for _, c := range cases {
		if rec := post(h, c.key, c.body); rec.Code != c.want {
			t.Errorf("key %q body %s: status %d; want %d", c.key, c.body, rec.Code, c.want)
		}
	}
}

func testFailedNotStored(t *testing.T, newServer NewServerFunc) {
	h := newServer(start())
	wantStatus(t, post(h, "k1", `{"from":"carol","to":"bob","amount_cents":100}`), http.StatusConflict)
	// Client fixes the request and retries with the same key.
	wantStatus(t, post(h, "k1", `{"from":"alice","to":"bob","amount_cents":100}`), http.StatusCreated)
}

func testConcurrentSameKey(t *testing.T, newServer NewServerFunc) {
	// Many clients send the same retry at the same moment. A race window can be
	// very small, so the scenario is repeated on fresh servers; any single round
	// that moves money twice is a failure.
	const rounds, n = 300, 50
	for round := 0; round < rounds; round++ {
		h := newServer(start())
		codes := make([]int, n)
		startLine := make(chan struct{}) // all goroutines start together
		var wg sync.WaitGroup
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				<-startLine
				codes[i] = post(h, "same-key", aliceToBob).Code
			}(i)
		}
		close(startLine)
		wg.Wait()
		created := 0
		for _, c := range codes {
			if c == http.StatusCreated {
				created++
			}
		}
		if created != 1 || balance(t, h, "alice") != 7500 {
			t.Fatalf("round %d: %d requests got 201 and alice = %d; want exactly 1 and 7500",
				round, created, balance(t, h, "alice"))
		}
	}
}

func testConcurrentDifferentKeys(t *testing.T, newServer NewServerFunc) {
	h := newServer(start())
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			post(h, fmt.Sprintf("k%d", i), `{"from":"alice","to":"carol","amount_cents":100}`)
		}(i)
	}
	wg.Wait()
	total := balance(t, h, "alice") + balance(t, h, "bob") + balance(t, h, "carol")
	if total != 10500 {
		t.Errorf("total = %d; want 10500 (money created or lost)", total)
	}
	if got := balance(t, h, "alice"); got != 0 {
		t.Errorf("alice = %d; want 0 after 100 transfers of 100", got)
	}
}
