package problems

// DeepCopy - recursively copy a nested slice
// [[1, 2], [3, [4, 5]]] -> [[1, 2], [3, [4, 5]]] (new memory)
func DeepCopy(original []interface{}) []interface{} {
    // Your code here
    if original == nil {
        return nil
    }
    
    copy := make([]interface{}, len(original))
    for i, v := range original {
        if s, ok := v.([]interface{}); ok {
            copy[i] = DeepCopy(s)
        } else {
            copy[i] = v
        }
    }
    return copy
}
