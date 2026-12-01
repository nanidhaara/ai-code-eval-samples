// Package solution is the reference answer for Problem 1 (LRU cache).
package solution

import "container/list"

type entry struct {
	key, value int
}

// LRU is a fixed-capacity least-recently-used cache. Not safe for concurrent use.
type LRU struct {
	capacity int
	order    *list.List            // front = most recently used
	items    map[int]*list.Element // key -> element holding *entry
}

// New returns an empty cache. It panics if capacity < 1.
func New(capacity int) *LRU {
	if capacity < 1 {
		panic("lru: capacity must be at least 1")
	}
	return &LRU{
		capacity: capacity,
		order:    list.New(),
		items:    make(map[int]*list.Element, capacity),
	}
}

// Get returns the value for key and marks it as most recently used.
func (c *LRU) Get(key int) (int, bool) {
	el, ok := c.items[key]
	if !ok {
		return 0, false
	}
	c.order.MoveToFront(el)
	return el.Value.(*entry).value, true
}

// Put inserts or updates key and marks it as most recently used.
func (c *LRU) Put(key, value int) {
	if el, ok := c.items[key]; ok {
		// Update in place: same element, no eviction.
		el.Value.(*entry).value = value
		c.order.MoveToFront(el)
		return
	}
	if c.order.Len() == c.capacity {
		oldest := c.order.Back()
		c.order.Remove(oldest)
		delete(c.items, oldest.Value.(*entry).key)
	}
	c.items[key] = c.order.PushFront(&entry{key: key, value: value})
}

// Len returns the number of entries in the cache.
func (c *LRU) Len() int { return c.order.Len() }
