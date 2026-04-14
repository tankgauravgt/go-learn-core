# Module 02: Control Flow

## What You'll Learn

### If Statements

Go's `if` is clean but powerful:

```go
if x > 0 {
    // positive
} else if x < 0 {
    // negative
} else {
    // zero
}
```

**Key feature:** `if` can have a statement before the condition:

```go
if err := doSomething(); err != nil {
    return err // err is scoped to if block!
}
```

### For Loops

Go has **only one loop construct** — `for`. But it covers everything:

```go
// Classic
for i := 0; i < 10; i++ { }

// While-style
for i < 10 { i++ }

// Infinite
for { }

// Range
for i, v := range slice { }
```

### Switch

Go's switch is more flexible than C:

```go
switch x {
case 1:
    // x == 1
case 2, 3:  // multiple values
    // x == 2 or 3
default:
    // fallback
}
```

**No fall-through by default!** Use `fallthrough` explicitly to continue:

```go
switch x {
case 1:
    fmt.Println("one")
    fallthrough // continues to next case
case 2:
    fmt.Println("two") // runs after fallthrough from case 1
}
```

Switch without a value acts like if/else chain:

```go
switch {
case x < 0:
    // negative
case x == 0:
    // zero
case x > 0:
    // positive
}
```

### Goto

Yes, Go has `goto`. Use it wisely:

```go
func() {
    for {
        for {
            if condition {
                goto done // breaks out of both loops
            }
        }
    }
done:
    fmt.Println("escaped")
}()
```

## Problems

### Q1: If with Statement Scope
**File:** `problems/q1_if_scope.go`

Demonstrate that the variable declared in `if` statement is scoped only to the if block.

### Q2: Classic vs While vs Infinite
**File:** `problems/q2_loop_forms.go`

Write three functions that all sum numbers 1 to 100 using each loop form.

### Q3: FizzBuzz Variations
**File:** `problems/q3_fizzbuzz.go`

Classic FizzBuzz, then variations:
1. Print FizzBuzz but with your own twist
2. Return a slice instead of printing
3. Handle arbitrary multiples (not just 3 and 5)

### Q4: Switch Expression
**File:** `problems/q4_switch_expr.go`

Write a function that converts a digit (0-9) to its word form using switch. Handle invalid input.

### Q5: Switch with Type
**File:** `problems/q5_switch_type.go`

Given an `interface{}`, use type switch to determine the underlying type and return a description.

### Q6: Range Loop Deep Dive
**File:** `problems/q6_range_loop.go`

Given a slice, demonstrate:
1. Index and value
2. Value only (blank index)
3. Index only (blank value)
4. What happens when you modify `v` in the loop?
5. What happens when you modify the slice inside the loop?

### Q7: Break and Continue
**File:** `problems/q7_break_continue.go`

Find the first number divisible by both 7 and 13, greater than 100, using nested loops.

### Q8: Labeled Break
**File:** `problems/q8_labeled_break.go`

Use a labeled break to exit a nested loop from an inner switch.

### Q9: Goto Escape
**File:** `problems/q9_goto_escape.go`

Use goto to implement a state machine with 3 states that transitions and eventually exits cleanly.

### Q10: Sum of Squares
**File:** `problems/q10_sum_of_squares.go`

Return sum of squares of first n natural numbers. But:
1. Use only `for` (no公式)
2. Check for overflow (what's the max n before overflow?)

## Test Cases

```go
package problems

func TestSumOfSquares(t *testing.T) {
    if SumOfSquares(3) != 14 { // 1² + 2² + 3² = 14
        t.Error("SumOfSquares(3) failed")
    }
    if SumOfSquares(10) != 385 {
        t.Error("SumOfSquares(10) failed")
    }
}

func TestFirstDivisible(t *testing.T) {
    if got := FirstDivisible(); got != 182 {
        t.Errorf("FirstDivisible() = %d, want 182", got)
    }
}
```
