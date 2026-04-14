# Module 12: Testing

## What You'll Learn

### Basic Test File

```go
package problems

import "testing"

func TestAdd(t *testing.T) {
    if add(2, 3) != 5 {
        t.Error("add(2, 3) != 5")
    }
}
```

Run: `go test ./...`

### Test Functions

- `TestXxx(t *testing.T)` — regular tests
- `BenchmarkXxx(b *testing.B)` — benchmarks
- `ExampleXxx()` — executable examples (used in docs)
- `TestMain(m *testing.M)` — setup/teardown

### Assertions

Standard library has no built-in assertions. Options:

```go
// Manual
if got != want {
    t.Errorf("got %d, want %d", got, want)
}

// Using testify/require
require.Equal(t, want, got)
```

### Table-Driven Tests

```go
tests := []struct {
    name string
    a, b int
    want int
}{
    {"add", 2, 3, 5},
    {"sub", 5, 3, 2},
}

for _, tt := range tests {
    t.Run(tt.name, func(t *testing.T) {
        if got := add(tt.a, tt.b); got != tt.want {
            t.Errorf("add() = %d, want %d", got, tt.want)
        }
    })
}
```

### Subtests

```go
t.Run("subtest name", func(t *testing.T) {
    // subtest code
})
```

### Benchmarks

```go
func BenchmarkSum(b *testing.B) {
    for i := 0; i < b.N; i++ {
        Sum(1, 2, 3)
    }
}
```

Run: `go test -bench=. ./...`

### Examples

```go
func ExampleAdd() {
    fmt.Println(add(2, 3))
    // Output: 5
}
```

## Problems (8 Questions)

### Q1: Basic Test
**File:** `problems/q1_basic_test.go`

Write tests for a string utility function.

### Q2: Table-Driven Test
**File:** `problems/q2_table_test.go`

Write table-driven tests for a function with multiple cases.

### Q3: Subtests
**File:** `problems/q3_subtests.go`

Use subtests to organize related tests.

### Q4: Benchmark
**File:** `problems/q4_benchmark.go`

Write benchmarks for string concatenation methods.

### Q5: TestMain
**File:** `problems/q5_testmain.go`

Use TestMain for setup that runs once.

### Q6: Testify Usage
**File:** `problems/q6_testify.go`

Use testify/require for cleaner assertions.

### Q7: Error Testing
**File:** `problems/q7_error_test.go`

Test functions that return errors.

### Q8: Mock Example
**File:** `problems/q8_mock.go`

Create a simple interface and mock for testing.

## Test Cases

```go
package problems

import "testing"

func TestAdd(t *testing.T) {
    tests := []struct {
        name string
        a, b int
        want int
    }{
        {"basic", 1, 2, 3},
        {"negative", -1, 1, 0},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            if got := add(tt.a, tt.b); got != tt.want {
                t.Errorf("add(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.want)
            }
        })
    }
}
```
