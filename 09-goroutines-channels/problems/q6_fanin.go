package problems

import "fmt"

// FanIn merges multiple channels into one
func FanIn(chs ...<-chan int) <-chan int {
    result := make(chan int)
    
    for _, ch := range chs {
        go func(c <-chan int) {
            for v := range c {
                result <- v
            }
        }(ch)
    }
    
    return result
}

func FanInDemo() {
    ch1 := make(chan int, 1)
    ch2 := make(chan int, 1)
    
    ch1 <- 1
    ch2 <- 2
    close(ch1)
    close(ch2)
    
    merged := FanIn(ch1, ch2)
    
    for v := range merged {
        fmt.Println("Received:", v)
    }
}
