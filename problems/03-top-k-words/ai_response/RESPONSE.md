# Response under evaluation

> **Note:** This is a sample response written for this exercise to show the
> kind of mistake AI models often make on this problem. It is not output
> copied from a specific model. The full code is in `topk.go` in this folder.

---

I found and fixed the issues in the original code:

1. **Performance:** The nested loop made it O(n²). I replaced it with a hash
   map, so counting is now O(n).
2. **Crash:** `counts[:k]` panicked when `k` was larger than the number of
   words. I now cap `k` at the length of the result.
3. **Punctuation and case:** Words are trimmed of punctuation and lowercased,
   so `Error,` and `error` are counted together.

```go
for _, w := range strings.Fields(text) {
	w = strings.ToLower(strings.Trim(w, ".,!?;:\"'"))
	if w != "" {
		counts[w]++
	}
}
...
sort.Slice(result, func(i, j int) bool {
	return result[i].Count > result[j].Count
})
if k > len(result) {
	k = len(result)
}
return result[:k]
```

The function is now efficient, handles all edge cases, and always returns
results sorted by frequency.
