# Module 10: Defer, Panic & Recover

## What You'll Learn

### defer

Executes when surrounding function returns:

```go
func f() {
    defer fmt.Println("world")
    fmt.Println("hello")
    return
}
// Output: "hello", "world" (defer runs after return)
```

**LIFO:** Multiple defers execute in reverse order (stack).

**Evaluated at defer time:** Arguments are evaluated immediately.

### panic

Go's panic is like exceptions:

```go
panic("something bad")  // causes panic
```

- Stops normal execution
- Runs deferred functions (LIFO)
- Crashes the program (unless recovered)

### recover()

Stops a panic from crashing:

```go
func safeCall() {
    defer func() {
        if r := recover(); r != nil {
            fmt.Println("recovered:", r)
        }
    }()
    panic("oh no!")
}
```

### When to Use

**defer:**
- Unlock mutexes
- Close files
- Close database connections
- Log exit

**panic:**
- Programming errors (violated invariants)
- NOT for expected errors (use error returns)

**recover():**
- Only in deferred functions
- Graceful degradation
- Web server request recovery

## Problems (8 Questions)

### Q1: defer LIFO
**File:** `problems/q1_defer_lifo.go`

Show multiple defers execute in LIFO order.

### Q2: defer with Arguments
**File:** `problems/q2_defer_args.go`

Demonstrate that defer evaluates arguments immediately.

### Q3: panic Basics
**File:** `problems/q3_panic.go`

Show what happens with panic and how it unwinds.

### Q4: Recover
**File:** `problems/q4_recover.go`

Recover from a panic and continue execution.

### Q5: Defer with Mutex
**File:** `problems/q5_defer_mutex.go`

Use defer to ensure mutex unlock (safe pattern).

### Q6: Panic in Defer
**File:** `problems/q6_panic_in_defer.go`

What happens if panic is called in a defer?

### Q7: Multiple Panics
**File:** `problems/q7_multi_panic.go`

What if panic is called multiple times?

### Q8: Custom Panic-Recover
**File:** `problems/q8_custom_recover.go`

Build a wrapper that recovers and logs panics.

## Test Cases

```go
func TestRecover(t *testing.T) {
    didPanic := false
    func() {
        defer func() {
            if r := recover(); r != nil {
                didPanic = true
            }
        }()
        panic("test")
    }()
    if !didPanic {
        t.Error("should have panicked")
    }
}
```
