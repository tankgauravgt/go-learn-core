# go-learn-core 🐾

> Learn Go by solving problems. No fluff, no hand-holding — just real problems that teach you how the language actually works.

## Why This Repo?

Most Go tutorials teach you *about* the language. This repo teaches you *how to think in Go* by solving problems that expose the nuance, the edge cases, and the idiomatic patterns. Every topic is exhaustive — we go deep, not wide.

## Structure

Each module follows this pattern:

```
module-name/
├── README.md          # Concept guide + problem index
├── problems/          # Problem files (write your solution here)
│   ├── q1_*.go
│   └── q2_*.go
└── solutions/         # Reference solutions (learn from these)
    ├── q1_*.go
    └── q2_*.go
```

**Rules:**
1. Read the `README.md` in each module to understand the concept
2. Attempt the problems in `problems/` without peeking at solutions
3. Compare against `solutions/` — there are often multiple valid approaches
4. Each problem has a corresponding `_test.go` file with test cases

## How to Run Tests

```bash
# Run tests for a specific module
go test ./01-variables-types/problems/...

# Run with verbose output
go test -v ./01-variables-types/problems/...

# Run tests for all modules
go test ./...
```

## Modules

| # | Module | Topics Covered |
|---|--------|---------------|
| 01 | [Variables & Types](./01-variables-types/) | Declarations, zero values, type inference, constants, iota |
| 02 | [Control Flow](./02-control-flow/) | if/else, for loops, switch, goto |
| 03 | [Functions](./03-functions/) | Multiple returns, variadic, closures, recursion, first-class functions |
| 04 | [Packages & Imports](./04-packages-imports/) | Package structure, visibility, init, dot imports |
| 05 | [Slices & Maps](./05-slices-maps/) | Internals, append, make, map operations, nil behavior |
| 06 | [Structs & Methods](./06-structs-methods/) | Struct literals, methods, value/pointer receivers |
| 07 | [Interfaces](./07-interfaces/) | Empty interface, type assertions, type switches, idiom |
| 08 | [Error Handling](./08-error-handling/) | error type, custom errors, sentinel errors, wrapping |
| 09 | [Goroutines & Channels](./09-goroutines-channels/) | go keyword, channel types, select, deadlocks |
| 10 | [Defer, Panic & Recover](./10-defer-panic-recover/) | Defer semantics, panic flow, recover patterns |
| 11 | [Reflection](./11-reflection/) | reflect package, Kind vs Type, settable values |
| 12 | [Testing](./12-testing/) | t.Error, subtests, benchmarks, testify, mocks |

## Prerequisites

- Go 1.21 or later
- A terminal
- Determination

## Contributing

Found a better solution? Spotted a bug? Open an issue or PR. Learning is a conversation.

---

*This repo is designed to be exhaustive. If a topic exists in Go's core language and it's not here, it's a bug — open an issue.*
