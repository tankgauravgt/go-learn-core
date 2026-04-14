package problems

import "fmt"

// Type Switch - handle multiple types
func TypeSwitch(i interface{}) string {
    switch v := i.(type) {
    case int:
        return fmt.Sprintf("int: %d", v)
    case string:
        return fmt.Sprintf("string: %s", v)
    case bool:
        return fmt.Sprintf("bool: %t", v)
    case float64:
        return fmt.Sprintf("float64: %f", v)
    default:
        return fmt.Sprintf("unknown: %T", v)
    }
}
