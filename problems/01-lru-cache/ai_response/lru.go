// Package ai_response holds the response under evaluation for Problem 1.
// It contains deliberate bugs. Do not use it.
package ai_response

import "container/list"

type entry struct {
	key, value int
}

type LRU struct {
	capacity int
	order    *list.List
	items    map[int]*list.Element
}

func New(capacity int) *LRU {
	return &LRU{capacity: capacity, order: list.New(), items: map[int]*list.Element{}}
}

func (c *LRU) Get(key int) (int, bool) {
	el, ok := c.items[key]
	if !ok {
		return 0, false
	}
	c.order.MoveToFront(el)
	return el.Value.(*entry).value, true
}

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

func (c *LRU) Len() int { return c.order.Len() }
