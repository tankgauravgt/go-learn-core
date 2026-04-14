# Module 05: Slices & Maps

## What You'll Learn

### Array vs Slice

Arrays are fixed-size; slices are dynamic:

```go
arr := [3]int{1, 2, 3}    // array - size is part of type
slice := []int{1, 2, 3}  // slice - dynamic
```

### Slice Internals

A slice is a struct with three fields:

```go
type SliceHeader struct {
    Data uintptr  // pointer to underlying array
    Len  int      // current length
    Cap  int      // capacity (max length before realloc)
}
```

### make() vs new()

```go
s1 := make([]int, 10)      // slice with len=10, cap=10, zeroed
s2 := make([]int, 10, 100)  // slice with len=10, cap=100
s3 := new([]int)            // pointer to nil slice!
```

### append()

```go
s := []int{1, 2}
s = append(s, 3) // append returns new slice
```

If `len + 1 > cap`, append allocates a new larger array (usually 2x).

### Nil Slices vs Empty Slices

```go
var nilSlice []int          // nil slice - len=0, cap=0, Data=nil
emptySlice := []int{}       // empty slice - len=0, cap=0, Data!=nil
madeSlice := make([]int, 0)  // empty slice - len=0, cap=0
```

Both behave the same, but `nilSlice` is more memory efficient.

### Map Internals

Maps are hash tables with buckets. They're reference types:

```go
m := make(map[string]int)
m["a"] = 1
delete(m, "a")
```

### Nil Map

```go
var nilMap map[string]int  // nil map - reading returns zero, writing PANICS
```

Always use `make()` to initialize maps before writing.

### Map Order

Map iteration order is **random**. Never rely on order.

## Problems (10+ Questions)

### Q1: Slice Anatomy
**File:** `problems/q1_slice_anatomy.go`

Create slices with make() at different capacities and observe how append behaves.

### Q2: Slice Re-slicing
**File:** `problems/q2_reslice.go`

Given a slice, create a subslice and demonstrate that both share the same underlying array.

### Q3: Slice Copy
**File:** `problems/q3_slice_copy.go`

Copy a slice using copy(). What happens when destination is smaller?

### Q4: append() Mechanics
**File:** `problems/q4_append_mechanics.go`

Demonstrate append to a slice: does it modify in place or allocate?

### Q5: nil vs Empty
**File:** `problems/q5_nil_vs_empty.go`

Compare nil slice, empty slice with literal, and empty slice with make().

### Q6: Map Basics
**File:** `problems/q6_map_basics.go`

Basic map operations: insert, retrieve, delete, check existence.

### Q7: Map with Struct
**File:** `problems/q7_map_struct.go`

Use a map with struct values. Implement a simple phonebook.

### Q8: Map Iteration
**File:** `problems/q8_map_iteration.go`

Iterate a map and demonstrate random order. Use two iterations and compare.

### Q9: Delete from Map
**File:** `problems/q9_map_delete.go`

Delete entries and handle the case of deleting a non-existent key.

### Q10: Map Capacity
**File:** `problems/q10_map_capacity.go`

Pre-allocate a map with hint. Measure performance difference.

### Q11: Slice of Maps
**File:** `problems/q11_slice_of_maps.go`

Create []map[string]int and demonstrate nested operations.

### Q12: Map of Slices
**File:** `problems/q12_map_of_slices.go`

Create map[string][]int and implement append to the slice value.

## Test Cases

```go
func TestSliceCopy(t *testing.T) {
    src := []int{1, 2, 3, 4, 5}
    dst := make([]int, 2)
    n := copy(dst, src)
    // How many elements copied? What is dst now?
}
```
