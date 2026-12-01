# Problem 3: Reference solution, step by step

Code: [`solution/topk.go`](solution/topk.go) · Tests: [`conformance/conformance.go`](conformance/conformance.go)

## Step 1: Reproduce each complaint with a test

Before changing code, I turned each user report and each rule into a test case
and ran it against the legacy code:

```bash
go test -tags aieval ./problems/03-top-k-words/legacy/
```

**8 of 11 cases fail.** Each failure points to one bug.

## Step 2: List the bugs

| # | Bug in legacy code | Symptom | Failing test |
|---|---|---|---|
| 1 | `strings.Fields` keeps punctuation attached (`Go,`) | Same word counted separately | `PunctuationIsNotPartOfWord`, `HyphenSplitsWords` |
| 2 | No lowercasing | `Apple` ≠ `apple` | `CaseInsensitive` |
| 3 | `counts[:k]` with no bounds check | **Panic** when k > unique words, or k < 0 | `KLargerThanUniqueWords`, `KNegative`, `EmptyText` |
| 4 | Sort compares count only | Tie order is not defined | `TiesAreAlphabetical`, `TiesAfterCount` |
| 5 | Linear search through `counts` for every word | O(n × u): slow on large text | benchmark |

## Step 3: Fix each bug

**Bugs 1 and 2: split and normalize.** Split on anything that is not a letter
or digit, then lowercase:

```go
isSep := func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }
for _, w := range strings.FieldsFunc(text, isSep) {
	counts[strings.ToLower(w)]++
}
```

`unicode.IsLetter` handles `café` and `naïve` correctly. A hard-coded list of
punctuation would miss characters like `-`, `(` or `…`.

**Bug 5: count with a map.** One map increment per word is O(1) on average,
so counting is O(n) instead of O(n × u).

**Bug 4: define the order completely.** Compare count, then word:

```go
slices.SortFunc(out, func(a, b WordCount) int {
	if a.Count != b.Count {
		return b.Count - a.Count
	}
	return strings.Compare(a.Word, b.Word)
})
```

This matters even more after the fix for bug 5: the words now come out of a
Go map, whose iteration order is **random on purpose**. Without the second
comparison, ties would come out in a different order on each call.

**Bug 3: never slice past the end.**

```go
if k <= 0 {
	return []WordCount{}
}
...
return out[:min(k, len(out))]
```

## Step 4: Measure

`go test -run xxx -bench . ./problems/03-top-k-words/solution/` on 20,000 words
(17,576 unique), on my machine:

| Version | Time per call |
|---|---|
| Legacy | ~1186 ms |
| Fixed | ~17 ms |

About **70× faster**. The exact numbers depend on the machine; the ratio grows
with the number of unique words.

## Possible further improvement

If `k` is much smaller than `u`, a min-heap of size k gives O(n + u log k)
instead of sorting all unique words. I kept the full sort because it is
simpler, and sorting is not the bottleneck at this size. I would switch only if
a benchmark showed it mattered.
