// Package conformance holds the tests every answer to Problem 1 must pass.
// The reference solution and the AI response both run these same tests.
package conformance

import "testing"

// Cache is the API every answer to this problem must provide.
type Cache interface {
	Get(int) (int, bool)
	Put(int, int)
	Len() int
}

// Run runs every test case against caches made by newCache.
func Run(t *testing.T, newCache func(int) Cache) {
	cases := []struct {
		name string
		fn   func(*testing.T, func(int) Cache)
	}{
		{"ExampleFromProblem", testExampleFromProblem},
		{"UpdateDoesNotCreateSecondEntry", testUpdateDoesNotCreateSecondEntry},
		{"UpdateDoesNotEvict", testUpdateDoesNotEvict},
		{"UpdateThenInsertKeepsUpdatedKey", testUpdateThenInsertKeepsUpdatedKey},
		{"CapacityOne", testCapacityOne},
		{"MissDoesNotChangeOrder", testMissDoesNotChangeOrder},
		{"ManyUpdatesThenEvictions", testManyUpdatesThenEvictions},
		{"NewPanicsOnZeroCapacity", testNewPanicsOnZeroCapacity},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { tc.fn(t, newCache) })
	}
}

func expect(t *testing.T, c Cache, key, want int, wantOK bool) {
	t.Helper()
	got, ok := c.Get(key)
	if got != want || ok != wantOK {
		t.Fatalf("Get(%d) = %d, %v; want %d, %v", key, got, ok, want, wantOK)
	}
}

func testExampleFromProblem(t *testing.T, newCache func(int) Cache) {
	c := newCache(2)
	c.Put(1, 1)
	c.Put(2, 2)
	expect(t, c, 1, 1, true)
	c.Put(3, 3)
	expect(t, c, 2, 0, false)
	c.Put(1, 10)
	c.Put(4, 4)
	expect(t, c, 3, 0, false)
	expect(t, c, 1, 10, true)
}

func testUpdateDoesNotCreateSecondEntry(t *testing.T, newCache func(int) Cache) {
	c := newCache(2)
	c.Put(1, 1)
	c.Put(2, 2)
	c.Put(1, 10) // update, 1 is now most recent
	if c.Len() != 2 {
		t.Fatalf("Len() = %d after update; want 2", c.Len())
	}
	c.Put(3, 3) // must evict 2, not 1
	expect(t, c, 1, 10, true)
	expect(t, c, 2, 0, false)
	expect(t, c, 3, 3, true)
}

func testUpdateDoesNotEvict(t *testing.T, newCache func(int) Cache) {
	c := newCache(2)
	c.Put(1, 1)
	c.Put(2, 2)
	c.Put(2, 20)
	expect(t, c, 1, 1, true)
	expect(t, c, 2, 20, true)
}

func testUpdateThenInsertKeepsUpdatedKey(t *testing.T, newCache func(int) Cache) {
	c := newCache(2)
	c.Put(1, 1)
	c.Put(2, 2)
	c.Put(2, 20) // order: 2, 1
	c.Put(3, 3)  // must evict 1
	expect(t, c, 2, 20, true)
	expect(t, c, 3, 3, true)
	expect(t, c, 1, 0, false)
}

func testCapacityOne(t *testing.T, newCache func(int) Cache) {
	c := newCache(1)
	c.Put(1, 1)
	c.Put(2, 2)
	expect(t, c, 1, 0, false)
	expect(t, c, 2, 2, true)
	c.Put(2, 3)
	expect(t, c, 2, 3, true)
	if c.Len() != 1 {
		t.Fatalf("Len() = %d; want 1", c.Len())
	}
}

func testMissDoesNotChangeOrder(t *testing.T, newCache func(int) Cache) {
	c := newCache(2)
	c.Put(1, 1)
	c.Put(2, 2)
	expect(t, c, 9, 0, false)
	c.Put(3, 3) // 1 is still least recent
	expect(t, c, 1, 0, false)
}

func testManyUpdatesThenEvictions(t *testing.T, newCache func(int) Cache) {
	c := newCache(3)
	for i := 0; i < 100; i++ {
		c.Put(i%3, i)
	}
	if c.Len() != 3 {
		t.Fatalf("Len() = %d; want 3", c.Len())
	}
	// The last three puts were key 1 (i=97), key 2 (i=98), key 0 (i=99),
	// so key 1 is the least recently used and must be evicted.
	c.Put(7, 7)
	expect(t, c, 1, 0, false)
	expect(t, c, 0, 99, true)
	expect(t, c, 2, 98, true)
	expect(t, c, 7, 7, true)
}

func testNewPanicsOnZeroCapacity(t *testing.T, newCache func(int) Cache) {
	defer func() {
		if recover() == nil {
			t.Fatal("New(0) did not panic")
		}
	}()
	newCache(0)
}
