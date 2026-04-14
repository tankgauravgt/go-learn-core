# Module 08: Error Handling

## What You'll Learn

### error Type

```go
type error interface {
    Error() string
}
```

### Creating Errors

```go
// Simple
errors.New("something went wrong")

// With formatting (Go 1.13+)
fmt.Errorf("value %d is invalid", 42)

// Custom error type
type MyError struct {
    Msg string
    Code int
}

func (e *MyError) Error() string {
    return fmt.Sprintf("%d: %s", e.Code, e.Msg)
}
```

### Sentinel Errors

Predefined errors for comparison:

```go
var ErrNotFound = errors.New("not found")

if err == ErrNotFound {
    // handle not found
}
```

### Error Wrapping (Go 1.13+)

```go
fmt.Errorf("operation failed: %w", err)
```

`errors.Is()` and `errors.As()` unwrap recursively.

### Error Handling Patterns

1. Propagate up the call stack
2. Wrap with context
3. Check for specific errors
4. Don't ignore errors (except when truly not needed)

### is() and as()

```go
// is - check for wrapped error
if errors.Is(err, ErrNotFound) {
    // handles wrapped too
}

// as - extract wrapped error
var myErr *MyError
if errors.As(err, &myErr) {
    // use myErr
}
```

## Problems (10 Questions)

### Q1: Basic Error
**File:** `problems/q1_basic_error.go`

Create and return a basic error.

### Q2: Custom Error Type
**File:** `problems/q2_custom_error.go`

Create a custom error with additional fields.

### Q3: Error Wrapping
**File:** `problems/q3_error_wrap.go`

Wrap errors with context using %w.

### Q4: errors.Is
**File:** `problems/q4_errors_is.go`

Use errors.Is to check wrapped errors.

### Q5: errors.As
**File:** `problems/q5_errors_as.go`

Use errors.As to extract wrapped custom error.

### Q6: Sentinel Errors
**File:** `problems/q6_sentinel.go`

Define and use sentinel errors.

### Q7: Multiple Error Types
**File:** `problems/q7_multi_error.go`

Handle functions that return different error types.

### Q8: Error in goroutine
**File:** `problems/q8_goroutine_error.go`

How to handle errors from goroutines (channel pattern).

### Q9: Error Variables
**File:** `problems/q9_error_vars.go`

Use package-level error variables.

### Q10: Retry Pattern
**File:** `problems/q10_retry.go`

Implement retry logic with exponential backoff.

## Test Cases

```go
func TestErrorWrap(t *testing.T) {
    err := fmt.Errorf("context: %w", errors.New("original"))
    if !errors.Is(err, errors.New("original")) {
        t.Error("errors.Is should unwrap")
    }
}
```
