# Response under evaluation

> **Note:** This is a sample response written for this exercise to show the
> kind of mistake AI models often make on this problem. It is not output
> copied from a specific model. The code is in `lru.go` in this folder.

---

Here's an efficient LRU cache in Go using a hash map and a doubly linked list,
so both `Get` and `Put` run in O(1) time.

```go
func (c *LRU) Put(key, value int) {
	if el, ok := c.items[key]; ok {
		el.Value.(*entry).value = value
	}
	if c.order.Len() >= c.capacity {
		oldest := c.order.Back()
		c.order.Remove(oldest)
		delete(c.items, oldest.Value.(*entry).key)
	}
	c.items[key] = c.order.PushFront(&entry{key, value})
}
```

**How it works:**

- The map gives O(1) lookup from key to list node.
- The list keeps entries in usage order, most recent at the front.
- When the cache is full, we remove the node at the back, which is the least
  recently used.
- When a key already exists, we update its value and move it to the front.

This handles all the edge cases, including updates to existing keys.
