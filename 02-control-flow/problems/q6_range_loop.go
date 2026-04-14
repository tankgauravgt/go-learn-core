package problems

// Range Loop Deep Dive

// Q6a: Index and value
func RangeWithBoth() []string {
    s := []string{"a", "b", "c"}
    result := make([]string, 0, len(s))
    // Your code here
    for i, v := range s {
        result = append(result, "index:"+string(rune('0'+i))+"value:"+v)
    }
    return result
}

// Q6b: Value only (blank index)
func RangeWithValueOnly() []string {
    s := []string{"a", "b", "c"}
    result := make([]string, 0, len(s))
    // Your code here
    for _, v := range s {
        result = append(result, v)
    }
    return result
}

// Q6c: Index only (blank value)
func RangeWithIndexOnly() []int {
    s := []string{"a", "b", "c"}
    result := make([]int, 0, len(s))
    // Your code here
    for i := range s {
        result = append(result, i)
    }
    return result
}

// Q6d: Modify slice values in range
// What does this return?
func ModifyInRange() []int {
    s := []int{1, 2, 3}
    // Try modifying v - does it affect s?
    for _, v := range s {
        v = v * 2 // This only modifies the local copy!
    }
    return s // Still [1, 2, 3] - the slice wasn't modified
    
    // To modify, use indices:
    // for i := range s { s[i] *= 2 }
}

// Q6e: Modify slice structure in range (append/remove)
// What does this return?
func ModifyStructureInRange() []int {
    s := []int{1, 2, 3}
    // What happens if we append to s inside the loop?
    for _, v := range s {
        s = append(s, v) // Keeps growing - infinite loop potential!
    }
    // This will cause issues - try it
    return s
}
