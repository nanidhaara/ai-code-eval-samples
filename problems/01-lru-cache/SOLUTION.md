# Problem 1: Reference solution, step by step

Code: [`solution/lru.go`](solution/lru.go) · Tests: [`conformance/conformance.go`](conformance/conformance.go)

## Step 1: Pick the data structures

We need two things in O(1):

| Need | Structure |
|---|---|
| Find a key fast | `map[int]*list.Element` |
| Know which key is least recently used, and move any key to "most recent" fast | doubly linked list (`container/list`) |

The list holds entries in usage order: **front = most recent, back = least
recent**. The map points from a key straight to its list node, so we never
search the list.

Each node stores the key too (`entry{key, value}`). We need the key when we
evict from the back, to delete it from the map.

## Step 2: `Get`

1. Look up the key in the map. Not found → return `0, false`. Do not touch the list.
2. Found → move its node to the front, return the value.

## Step 3: `Put` (this is where the bugs usually are)

Handle the two cases **separately**:

**Key already exists (update):**

1. Change the value inside the existing node.
2. Move that node to the front.
3. **Return.** No new node, no eviction: the number of entries did not change.

**Key is new (insert):**

1. If the cache is full, remove the node at the back and delete its key from
   the map.
2. Push a new node to the front and store it in the map.

## Step 4: Validate input

`New` panics on `capacity < 1`. Without this check, capacity 0 makes `Put`
call `Back()` on an empty list and crash later with a less clear error.

## Complexity

| Operation | Time | Notes |
|---|---|---|
| `Get` | O(1) average | map lookup + `MoveToFront` |
| `Put` | O(1) average | map lookup + at most one remove and one push |
| Memory | O(capacity) | one map entry and one list node per key |

## Invariant to check in review

**Every key in the map has exactly one node in the list, and every node in the
list has its key in the map.** In other words, `len(items) == order.Len()`
always. Most broken LRU caches break this invariant first.
