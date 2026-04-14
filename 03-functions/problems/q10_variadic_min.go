package problems

// Min - variadic function that returns minimum value
// Return 0 or error for empty input
func Min(nums ...int) int {
    // Your code here
    if len(nums) == 0 {
        return 0
    }
    min := nums[0]
    for _, n := range nums[1:] {
        if n < min {
            min = n
        }
    }
    return min
}

// Max - variadic function that returns maximum value
func Max(nums ...int) int {
    // Your code here
    if len(nums) == 0 {
        return 0
    }
    max := nums[0]
    for _, n := range nums[1:] {
        if n > max {
            max = n
        }
    }
    return max
}
