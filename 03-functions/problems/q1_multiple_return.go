package problems

import "strconv"

// Multiple Return - Parse string to int with error
func ParseInt(s string) (int, error) {
    // Your code here
    v, err := strconv.Atoi(s)
    if err != nil {
        return 0, err
    }
    return v, nil
}
