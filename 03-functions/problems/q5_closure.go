package problems

// Counter - factory function that returns a closure
// Each call to Counter() creates an independent counter
func Counter() func() int {
    // Your code here - create a closure that captures count
    count := 0
    return func() int {
        count++
        return count
    }
}
