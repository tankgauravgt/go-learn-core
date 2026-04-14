package problems

// Empty Interface - can hold any value
func EmptyInterface() []interface{} {
    items := make([]interface{}, 0)
    
    items = append(items, 42)
    items = append(items, "hello")
    items = append(items, true)
    items = append(items, 3.14)
    
    return items
}

// ExtractValues - get values back out
func ExtractValues(items []interface{}) (int, string, bool, float64) {
    // Type switch or assertions needed
    i := items[0].(int)
    s := items[1].(string)
    b := items[2].(bool)
    f := items[3].(float64)
    return i, s, b, f
}
