# Problem 1: LRU cache

**Area:** data structures · **Difficulty:** medium · **Language:** Go

## Task

Implement a fixed-size cache that removes the **least recently used** entry
when it is full.

```go
type LRU struct { /* ... */ }

func New(capacity int) *LRU
func (c *LRU) Get(key int) (int, bool)
func (c *LRU) Put(key, value int)
func (c *LRU) Len() int
```

## Rules

1. `New` panics if `capacity < 1`.
2. `Get` returns the value and `true` if the key exists, otherwise `0, false`.
   A successful `Get` makes the key the **most** recently used.
3. `Put` inserts or updates a key. Either way, the key becomes the most
   recently used.
4. If `Put` adds a **new** key and the cache is already full, the least
   recently used key is removed first.
5. `Get` and `Put` must run in **O(1)** average time.
6. Thread safety is **not** required.

## Example

```go
c := New(2)
c.Put(1, 1)
c.Put(2, 2)
c.Get(1)      // 1, true   -> order (most recent first): 1, 2
c.Put(3, 3)   // full: removes 2
c.Get(2)      // 0, false
c.Put(1, 10)  // update: 1 becomes most recent -> 1, 3
c.Put(4, 4)   // full: removes 3
c.Get(3)      // 0, false
c.Get(1)      // 10, true
```

## What a correct answer must handle

- Updating an existing key must **not** create a second entry.
- Updating an existing key must **not** evict anything.
- Capacity 1.
- `Get` on a missing key must not change the order.

## Why this problem is a good test for an AI model

The common solution (hash map + doubly linked list) is well known, so models
usually produce code that *looks* right. The bugs hide in the **update path**
of `Put`, which simple examples often do not exercise.
