# Module 03: Functions

## What You'll Learn

### Multiple Return Values

Go's killer feature for error handling:

```go
func divide(a, b int) (int, error) {
    if b == 0 {
        return 0, errors.New("division by zero")
    }
    return a / b, nil
}

result, err := divide(10, 2)
```

### Named Return Values

Go allows naming return values — they act like variables inside the function:

```go
func split(sum int) (x, y int) {
    x = sum * 4 / 9
    y = sum - x
    return // naked return - returns x and y
}
```

**Warning:** Only use named returns in short functions. Long functions with named returns reduce readability.

### Variadic Functions

```go
func sum(nums ...int) int {
    total := 0
    for _, n := range nums {
        total += n
    }
    return total
}

sum(1, 2, 3)           // 6
sum(1, 2, 3, 4, 5)     // 15
sum()                  // 0
```

### First-Class Functions

Functions are values in Go:

```go
func add(a, b int) int { return a + b }
func multiply(a, b int) int { return a * b }

func operate(fn func(int, int) int, a, b int) int {
    return fn(a, b)
}

operate(add, 3, 4)      // 7
operate(multiply, 3, 4) // 12
```

### Closures

Functions that capture their environment:

```go
func adder() func(int) int {
    sum := 0
    return func(x int) int {
        sum += x
        return sum
    }
}

add5 := adder()
add5(3)  // 3
add5(5)  // 8 (sum persists!)
```

### Recursion

Go supports recursion:

```go
func factorial(n int) int {
    if n <= 1 {
        return 1
    }
    return n * factorial(n-1)
}
```

**Stack depth:** Go has no tail-call optimization, but it does have a configurable stack size.

## Problems

### Q1: Multiple Returns with Error Handling
**File:** `problems/q1_multiple_return.go`

Write a function that parses a string to int, returning (int, error).

### Q2: Named Return Values
**File:** `problems/q2_named_return.go`

Use named return values to return min and max of three numbers.

### Q3: Variadic Sum and Average
**File:** `problems/q3_variadic.go`

Write variadic functions for sum and average. Handle edge cases (empty input).

### Q4: Function as Parameter
**File:** `problems/q4_func_param.go`

Write `ApplyTwice` that applies a function twice to a value.

### Q5: Closure Counter
**File:** `problems/q5_closure.go`

Create a counter that increments and returns current count. Demonstrate that each call to the factory creates an independent counter.

### Q6: Fibonacci with Memoization
**File:** `problems/q6_fibonacci.go`

Implement Fibonacci using a closure for memoization. Compare performance with naive recursion.

### Q7: Curry Function
**File:** `problems/q7_curry.go`

Implement a curried add function: `add(a)(b)` returns `a+b`.

### Q8: Recursive Deep Copy
**File:** `problems/q8_recursive_copy.go`

Given a nested slice, write a recursive function to deep copy it.

### Q9: Defer in Functions
**File:** `problems/q9_defer_basic.go`

Demonstrate that defer executes even after return. Show multiple defers (LIFO order).

### Q10: Function Variadic
**File:** `problems/q10_variadic_min.go`

Implement a `min` function that takes any number of ints and returns the minimum.

## Test Cases

```go
func TestMultipleReturn(t *testing.T) {
    v, err := ParseInt("42")
    if err != nil || v != 42 {
        t.Error("ParseInt failed")
    }
    _, err = ParseInt("not a number")
    if err == nil {
        t.Error("ParseInt should error on invalid input")
    }
}

func TestCounter(t *testing.T) {
    c1 := Counter()
    c2 := Counter()
    if c1() != 1 || c1() != 2 {
        t.Error("Counter c1 failed")
    }
    if c2() != 1 { // c2 is independent
        t.Error("Counter c2 failed")
    }
}
```
