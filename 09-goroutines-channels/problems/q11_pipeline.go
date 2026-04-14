package problems

import "fmt"

// Pipeline - chain of processing stages

// Generate sends numbers 1 to n
func Generate(n int) <-chan int {
    ch := make(chan int)
    go func() {
        for i := 1; i <= n; i++ {
            ch <- i
        }
        close(ch)
    }()
    return ch
}

// Double multiplies by 2
func Double(in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        for v := range in {
            out <- v * 2
        }
        close(out)
    }()
    return out
}

// Sum adds up all values
func Sum(in <-chan int) int {
    total := 0
    for v := range in {
        total += v
    }
    return total
}

func PipelineDemo() {
    result := Sum(Double(Generate(10)))
    fmt.Printf("Pipeline result: %d\n", result) // (1+2+...+10)*2 = 110
}
