# Module 11: Reflection

## What You'll Learn

### Why Reflection?

Sometimes you need to work with types you don't know at compile time:
- JSON marshaling/unmarshaling
- ORM frameworks
- Testing frameworks
- Generic utilities

### reflect.Type vs reflect.Value

```go
import "reflect"

t := reflect.TypeOf(x)  // type information
v := reflect.ValueOf(x) // value information
```

### Kind vs Type

```go
type MyInt int

var x MyInt = 7
t := reflect.TypeOf(x)
t.Kind()  // reflect.Int (the underlying type)
t.Name()  // "MyInt" (the named type)
```

### Inspecting Structs

```go
t := reflect.TypeOf(&Person{})
for i := 0; i < t.NumField(); i++ {
    f := t.Field(i)
    fmt.Println(f.Name, f.Type)
}
```

### Setting Values

```go
v := reflect.ValueOf(&x)
v.Elem().SetInt(42)  // Must use Elem() for pointer, SetInt for int
```

### CanSet

Values obtained via `reflect.ValueOf()` are NOT settable by default:

```go
v := reflect.ValueOf(x)   // x is passed by value - copy!
v.CanSet()  // false

v := reflect.ValueOf(&x)   // pointer to x
v.Elem().CanSet()  // true
```

### reflect.DeepEqual

Compare values deeply:

```go
reflect.DeepEqual([]int{1,2}, []int{1,2})  // true
```

## Problems (8 Questions)

### Q1: TypeOf and ValueOf
**File:** `problems/q1_type_value.go`

Explore reflect.TypeOf and reflect.ValueOf.

### Q2: Kind vs Type
**File:** `problems/q2_kind_type.go`

Distinguish Kind (underlying) from Type (named).

### Q3: Struct Reflection
**File:** `problems/q3_struct_reflect.go`

Inspect struct fields dynamically.

### Q4: Set Values
**File:** `problems/q4_set_value.go`

Use reflection to set a value through interface{}.

### Q5: DeepEqual
**File:** `problems/q5_deep_equal.go`

Compare slices, maps, structs with DeepEqual.

### Q6: Map Keys
**File:** `problems/q6_map_keys.go`

Use reflection to iterate and print map keys/values.

### Q7: IsNil and IsValid
**File:** `problems/q7_isnil_valid.go`

Check for nil and valid reflect.Values.

### Q8: Create Slice
**File:** `problems/q8_create_slice.go`

Use reflection to create a slice of dynamic type.

## Test Cases

```go
func TestSetThroughReflection(t *testing.T) {
    var x int
    v := reflect.ValueOf(&x)
    v.Elem().SetInt(42)
    if x != 42 {
        t.Errorf("x = %d, want 42", x)
    }
}
```
