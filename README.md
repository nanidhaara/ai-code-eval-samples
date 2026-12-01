# AI code evaluation samples (Go)

Three software engineering problems, each with a reference solution, a sample
AI-style response that contains realistic mistakes, and a written evaluation
of that response. The same automated tests run against every answer.

I made this to show how I design problems that test AI reasoning about code,
write step-by-step solutions, and evaluate AI-generated code for correctness,
edge cases, efficiency and design.

## The problems

| # | Problem | Area | What makes it hard | Verdict on AI response |
|---|---|---|---|---|
| 1 | [LRU cache](problems/01-lru-cache/PROBLEM.md) | Data structures | Bugs hide in the update path, which the common example does not exercise | Reject |
| 2 | [Idempotent transfer API](problems/02-idempotent-transfer-api/PROBLEM.md) | REST API, concurrency | A check-then-act race that `go test -race` does not detect | Reject |
| 3 | [Top-k words](problems/03-top-k-words/PROBLEM.md) | Debugging, optimization | Several independent bugs; fixing one makes another more visible | Needs major fix |

Each problem folder has:

```
problems/NN-name/
├── PROBLEM.md        task, rules, and why it is a good test for a model
├── SOLUTION.md       step-by-step reference solution with complexity
├── EVALUATION.md     full evaluation of the AI response
├── conformance/      tests every answer must pass (shared)
├── solution/         reference code + tests (+ benchmark for #3)
├── ai_response/      the response under evaluation + its RESPONSE.md
└── legacy/           (#3 only) the code to debug
```

The scoring method is in [RUBRIC.md](RUBRIC.md).

## Run it

Requires Go 1.22 or newer.

```bash
# Reference solutions: all tests pass, with the race detector
go test -race ./...

# AI responses and legacy code: these tests are EXPECTED TO FAIL
go test -race -tags aieval ./problems/01-lru-cache/ai_response/
go test -race -tags aieval ./problems/02-idempotent-transfer-api/ai_response/
go test -tags aieval ./problems/03-top-k-words/ai_response/
go test -tags aieval ./problems/03-top-k-words/legacy/

# Benchmark: legacy vs fixed top-k
go test -run xxx -bench . ./problems/03-top-k-words/solution/
```

The failing tests are behind the `aieval` build tag, so `go test ./...` stays
green and CI checks only the reference solutions.

> The race detector needs cgo. On Windows, if `-race` fails with a cgo error,
> install a C compiler (for example via MSYS2) or drop `-race`. Problem 2's
> concurrency bug shows up most reliably **with** `-race`.

## About the AI responses

The responses in `ai_response/` are **samples written for this exercise**.
They copy mistakes that AI models commonly make on these kinds of tasks, but
they are not output from a specific model. Each `RESPONSE.md` says so at the
top.

## How this was built

I chose the problems, the bugs to look for and the evaluation approach. The
code and text were written with the help of Claude Code, an AI coding
assistant. I ran and checked all tests and benchmarks.
