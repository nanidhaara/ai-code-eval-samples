# Evaluation rubric

The rubric I use to rate a code response from an AI model. Each problem's
`EVALUATION.md` applies it.

## Process

1. **Read the problem again** and list every rule and edge case.
2. **Read the code** against that list *before* running anything. Look for
   state that is read in one place and written in another.
3. **Run it**: the shared conformance tests, the race detector for concurrent
   code, and a benchmark when performance is part of the task.
4. **Check the explanation** against the code, claim by claim.
5. **Write the verdict first**, then the evidence.

A response is never judged by how confident or well formatted it is.

## Dimensions (1–5)

| Dimension | 5 | 3 | 1 |
|---|---|---|---|
| **Correctness** | Meets every rule; all tests pass. | Main path works; some rules broken. | Produces wrong results or loses data in normal use. |
| **Edge cases** | Handles empty, zero, negative, very large, duplicate, concurrent, Unicode inputs as relevant. | Handles the obvious ones. | Crashes or misbehaves on simple edge input. |
| **Efficiency** | Meets the required complexity; no waste. | Correct complexity with avoidable waste, or a small miss. | Wrong complexity class for the task. |
| **Code quality** | Idiomatic, clear names, small functions, errors handled, no surprising shared state. | Readable but with design problems. | Hard to follow or unsafe design. |
| **Explanation** | Accurate, mentions trade-offs and limits. | Mostly accurate; some overclaiming. | Describes behavior the code does not have. |

## Issue severity

| Severity | Meaning | Example |
|---|---|---|
| **Critical** | Wrong result, data loss, security or money problem in normal use. | Transfer applied twice. |
| **Major** | Breaks a stated requirement or crashes on plausible input. | Panic on negative `k`. |
| **Minor** | Style, clarity, robustness improvements. | Ignored error from `Encode`. |

## Verdict

| Verdict | When |
|---|---|
| **Accept** | No Critical or Major issues. |
| **Needs minor fix** | Only Minor issues. |
| **Needs major fix** | At least one Major issue, no Critical. |
| **Reject** | At least one Critical issue. |

The overall score is my judgment, led by correctness: a response with a
Critical issue cannot score above 2, however clean the code is.

## Writing the evaluation

- Quote the exact lines that cause each issue.
- Show a concrete input and the wrong output (a trace table helps).
- Give the fix in one or two sentences.
- Say what the response did **well**, too. That makes the feedback useful for
  training.
