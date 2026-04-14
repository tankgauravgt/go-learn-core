package problems

// Variadic Sum and Average
// Handle edge case: empty input

func Sum(nums ...int) int {
    // Your code here
    total := 0
    for _, n := range nums {
        total += n
    }
    return total
}

func Average(nums ...int) float64 {
    // Your code here
    if len(nums) == 0 {
        return 0
    }
    return float64(Sum(nums...)) / float64(len(nums))
}
