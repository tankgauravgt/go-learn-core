package problems

import "fmt"

// Switch with Type - Determine underlying type of interface{}
func DescribeType(v interface{}) string {
    // Your code here - use type switch
    switch val := v.(type) {
    case int:
        return fmt.Sprintf("int: %d", val)
    case string:
        return fmt.Sprintf("string: %s", val)
    case bool:
        return fmt.Sprintf("bool: %t", val)
    case float64:
        return fmt.Sprintf("float64: %f", val)
    case []int:
        return fmt.Sprintf("[]int with %d elements", len(val))
    case map[string]int:
        return fmt.Sprintf("map[string]int with %d entries", len(val))
    default:
        return fmt.Sprintf("unknown type: %T", v)
    }
}
