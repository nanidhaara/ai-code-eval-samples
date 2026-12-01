# Problem 3: Evaluation of the AI response

Response: [`ai_response/RESPONSE.md`](ai_response/RESPONSE.md) · Rubric: [`RUBRIC.md`](../../RUBRIC.md)

## Verdict: **Needs major fix** (overall 3 / 5)

The response fixes the two problems users noticed most (speed and the crash
for large `k`) and mostly fixes case and punctuation. It misses that the
result order is now **random for ties**, still panics for negative `k`, and
handles punctuation with a short hard-coded list. It is better than the legacy
code, but not ready to merge.

## How I checked

1. Compared the response against the bug list in [SOLUTION.md](SOLUTION.md#step-2-list-the-bugs).
2. Ran the shared tests: `go test -tags aieval ./problems/03-top-k-words/ai_response/`
   → **5 of 11 tests fail.**
3. Ran the failing tie test several times: the output order changes between runs.

## Bug-by-bug check

| Legacy bug | Fixed? | Notes |
|---|---|---|
| 1. Punctuation kept | ⚠️ Partly | Only trims `. , ! ? ; : " '` from the ends. `well-known`, `(error)`, `error…` are still wrong. |
| 2. Case | ✅ Yes | |
| 3. Panic on slicing | ⚠️ Partly | Fixed for large `k`; `k = -1` still panics. |
| 4. Tie order | ❌ No, and now worse | See issue 1. |
| 5. O(n × u) | ✅ Yes | Map-based counting. |

## Issues

### 1. Tie order is now random: **Major**

`sort.Slice` compares only `Count`. In the legacy code ties came out in
first-seen order (wrong, but stable). Now the words come from a Go map, whose
iteration order is randomized, so **the same input gives different output on
different calls**:

```
TopK("one two", 10) = [{two 1} {one 1}]; want [{one 1} {two 1}]   (run 5)
```

The first runs happened to pass. For a UI, this means the list "jumps around"
on every refresh. It also breaks any test or cache that compares results.

The fix in the response made this bug **more** visible, which the response did
not notice. **Fix:** compare the word when counts are equal.

Failing tests: `TiesAreAlphabetical`, `TiesAfterCount`, `KLargerThanUniqueWords`
(fails on order, not on length).

### 2. Negative `k` still panics: **Major**

The bound check only handles `k > len(result)`. `TopK(text, -1)` reaches
`result[:-1]` and panics: the same kind of crash users reported.

Failing test: `KNegative`.

### 3. Punctuation handled by a fixed list: **Minor**

`strings.Trim` with a list of 8 characters only removes them from the ends of
a `Fields` token. Hyphens, brackets, dashes and ellipses are missed, and
`well-known` stays one word. Splitting with `unicode.IsLetter`/`IsDigit` is
both simpler and complete.

Failing test: `HyphenSplitsWords`.

## Explanation accuracy

| Claim | True? |
|---|---|
| "The nested loop made it O(n²)" | ⚠️ Close: it is O(n × u). Same idea, not exact. |
| "Counting is now O(n)" | ✅ Yes |
| "Handles all edge cases" | ❌ Negative `k` panics |
| "Always returns results sorted by frequency" | ⚠️ True, but the order within a frequency is random, which the response does not mention |

The response also did not show a test or a benchmark, so its claims were not
checked by the model itself.

## Scores

| Dimension | Score | Reason |
|---|---|---|
| Correctness | 2 | Non-deterministic output; panic remains. |
| Edge cases | 2 | Misses negative `k`, hyphens, brackets. |
| Efficiency | 5 | Right complexity. |
| Code quality | 4 | Short and clear. |
| Explanation | 3 | Clear and mostly right, but overclaims. |
