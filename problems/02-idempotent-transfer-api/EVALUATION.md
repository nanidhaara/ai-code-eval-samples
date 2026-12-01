# Problem 2: Evaluation of the AI response

Response: [`ai_response/RESPONSE.md`](ai_response/RESPONSE.md) · Rubric: [`RUBRIC.md`](../../RUBRIC.md)

## Verdict: **Reject** (overall 2 / 5)

The response handles validation and the simple retry case well, but it breaks
the main promise of the problem: **under concurrent retries, money can move
twice.** It also accepts a reused key with a different body. Its explanation
says the code is safe when it is not.

## How I checked

1. Read the handler against each row of the status table and each requirement.
2. Looked for every place shared state is read and then written later.
3. Ran the shared tests:
   `go test -race -tags aieval ./problems/02-idempotent-transfer-api/ai_response/`
   → **2 of 7 tests fail.**

## Issues

### 1. Check-then-act race: the same key can transfer twice: **Critical**

The handler takes the lock three separate times:

```go
s.mu.Lock(); existing, found := s.processed[key]; s.mu.Unlock()   // A: check
...
s.mu.Lock(); /* move money */ s.mu.Unlock()                       // B: act
s.mu.Lock(); s.processed[key] = t; s.mu.Unlock()                  // C: store
```

Two requests with the same key, at the same time:

| Time | Request 1 | Request 2 |
|---|---|---|
| 1 | A: key not found | |
| 2 | | A: key not found |
| 3 | B: alice −25.00 | |
| 4 | | B: alice −25.00 again |
| 5 | C: store t1 | C: store t2 (overwrites) |

Both clients get `201`, and alice pays twice. This is exactly the situation
idempotency keys exist for: a client that times out and retries.

Test result (the window is small, so the test repeats the scenario on fresh
servers):

```
--- FAIL: TestAIResponse/ConcurrentSameKeyMovesMoneyOnce
    round 13: 2 requests got 201 and alice = 5000; want exactly 1 and 7500
```

**Note for reviewers:** `go test -race` reports **no data race** here, because
every map access is inside a lock. The race detector finds unsynchronized
memory access, not wrong logic. This bug is found by reading the code. In my
runs the test caught it every time with `-race` (which changes scheduling) and
only sometimes without it.

**Fix:** do steps A, B and C inside a single critical section (see
[SOLUTION.md, step 2](SOLUTION.md#step-2-one-critical-section-for-check--transfer--store)).

### 2. Reused key with a different body returns the old result: **Major**

Only the result is stored, not the request, so the code cannot tell a retry
from a mistake. A client that reuses key `k1` for a *new* transfer of 99.99
gets `200` with the old 25.00 transfer, and thinks the new one succeeded.

Failing test: `KeyReusedWithDifferentBody` (`status = 200; want 422`).

### 3. The server shares the caller's map: **Minor**

`NewServer` stores the `balances` map it was given. Code outside the server
can change it without the lock, which is a data race waiting to happen.

### 4. Smaller points: **Minor**

- No body size limit: a very large body is read into memory.
- Unknown JSON fields are silently ignored (`"amount": 100` instead of
  `"amount_cents"` gives amount 0 → a confusing "invalid transfer").
- Error messages are vague (`invalid transfer` for two different problems).
- The return value of `Encode` is ignored without comment.

## What the response got right

- Correct Go 1.22 routing (`"POST /transfers"`, `r.PathValue`).
- Correct status codes for all validation cases.
- Failed transfers are not stored, as required.
- Sequential retries work.

## Explanation accuracy

| Claim | True? |
|---|---|
| "Retries never move money twice" | ❌ Only true for retries that do not overlap in time |
| "Safe for concurrent use and passes `go test -race`" | ⚠️ Passes `-race`, but is not safe: passing `-race` does not prove correctness |
| "Locking in small sections keeps contention low" | ⚠️ True, but this is the design choice that causes issue 1. The response presents a bug as a benefit |

## Scores

| Dimension | Score | Reason |
|---|---|---|
| Correctness | 1 | Double charge under concurrent retries; wrong result for reused key. |
| Edge cases | 3 | Validation is good; key reuse and body limits missing. |
| Efficiency | 4 | Fine for the problem size. |
| Code quality | 3 | Readable; shared input map and vague errors. |
| Explanation | 1 | Claims the exact property that is broken. |
