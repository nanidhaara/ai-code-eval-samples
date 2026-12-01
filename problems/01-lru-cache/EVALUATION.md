# Problem 1: Evaluation of the AI response

Response: [`ai_response/RESPONSE.md`](ai_response/RESPONSE.md) · Rubric: [`RUBRIC.md`](../../RUBRIC.md)

## Verdict: **Reject** (overall 2 / 5)

The code looks like the standard solution and passes the example in the
problem, but the update path of `Put` is wrong. Updating a key can silently
delete a **different** key, and leaves a stale node that later deletes the
updated key itself. The explanation claims behavior the code does not have.

## How I checked

1. Read the code against each rule in the problem.
2. Traced the update path by hand (below).
3. Ran the shared conformance tests:
   `go test -tags aieval ./problems/01-lru-cache/ai_response/`
   → **3 of 8 tests fail.**

## Issues

### 1. Updating a key evicts another key: **Critical**

```go
if el, ok := c.items[key]; ok {
	el.Value.(*entry).value = value   // updates, but does not return
}
if c.order.Len() >= c.capacity {     // runs on updates too
```

After updating, the code falls through to the eviction and insert logic.

Trace with capacity 2:

| Step | List (front → back) | Map keys | Correct? |
|---|---|---|---|
| `Put(1,1)`, `Put(2,2)` | 2, 1 | 1, 2 | ✅ |
| `Put(2,20)` | 2′, 2 | 2 | ❌ key 1 was evicted; old node for 2 is still in the list |
| `Put(3,3)` | 3, 2′ | 3 | ❌ evicting the stale node deleted key 2 from the map |

Result: after one update and one insert, `Get(2)` returns `0, false` and
`Get(1)` returns `0, false`. The cache has lost data it should have kept.

Failing tests: `UpdateDoesNotEvict`, `UpdateThenInsertKeepsUpdatedKey`.

**Fix:** move the node to the front and `return` inside the update branch.

### 2. The map and the list get out of sync: **Critical**

A consequence of issue 1: after an update the list has two nodes for the same
key. `Len()` counts list nodes, so it reports 2 while only one key can be read.
This breaks the invariant `len(items) == order.Len()`.

### 3. No check for capacity < 1: **Minor**

`New(0)` succeeds. The first `Put` then calls `Back()` on an empty list,
`Remove(nil)` and crashes with a nil pointer panic. The problem asks for a
clear panic in `New`. Failing test: `NewPanicsOnZeroCapacity`.

### 4. Why the example still passes

In the problem's example, the updated key (`1`) happened to be the least
recently used, so the wrongly evicted node *was* its own old node. The bug is
hidden exactly in the common test case. This is why I added tests that update
a key that is **not** at the back.

## Explanation accuracy

| Claim in the response | True? |
|---|---|
| "O(1) for Get and Put" | ✅ Yes |
| "When a key already exists, we update its value and move it to the front" | ❌ It never calls `MoveToFront`; it pushes a **new** node and keeps the old one |
| "This handles all the edge cases, including updates to existing keys" | ❌ Updates are the main bug |

An explanation that confidently describes correct behavior for broken code is
worse than no explanation, because a reader will trust it.

## Scores

| Dimension | Score | Reason |
|---|---|---|
| Correctness | 1 | Loses data after a normal update + insert. |
| Edge cases | 2 | Capacity check missing; update case wrong. |
| Efficiency | 4 | Right complexity, but leaks a node per update. |
| Code quality | 3 | Readable and idiomatic; branch structure causes the bug. |
| Explanation | 1 | Describes behavior the code does not have. |

## What an ideal response would have done

- Return early in the update branch.
- Validate capacity.
- Mention the invariant and show a test that updates a non-LRU key.
