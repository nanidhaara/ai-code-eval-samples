# Problem 3: Debug and speed up "top k words"

**Area:** debugging, optimization · **Difficulty:** easy–medium · **Language:** Go

## Situation

A teammate wrote [`legacy/legacy.go`](legacy/legacy.go). It is used to show the
most common words in support tickets. Users report three things:

1. "`Error,` and `error` show up as two different words."
2. "The page crashes for short tickets."
3. "Large tickets take seconds to load."

**Task:** find every bug, fix it, make it fast, and explain each change.

```go
type WordCount struct {
	Word  string
	Count int
}

func TopK(text string, k int) []WordCount
```

## The intended behavior

1. A **word** is a run of letters or digits (Unicode). Everything else
   (spaces, punctuation, hyphens) separates words. `well-known` is two words.
2. Words are compared **case-insensitively** and returned in lowercase.
3. Results are sorted by count, highest first. **Ties are sorted
   alphabetically**, so the output is always the same for the same input.
4. Return at most `k` results. If there are fewer unique words, return all of
   them. If `k <= 0`, return an empty slice. Never panic.
5. Run in **O(n + u log u)** time, where n is the text length and u the number
   of unique words.

## Example

```go
TopK("Go, go. GO! Rust rust; zig", 2)
// [{go 3} {rust 2}]
```

## Why this problem is a good test for an AI model

There are several **independent** bugs. Models often fix the one that is
mentioned (performance) and the most visible one (crash), and miss the quieter
ones (tie order depends on Go's random map order; punctuation handled with a
short hard-coded list).
