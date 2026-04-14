package problems

import "sync"

// Producer-Consumer pattern
func ProducerConsumer(numItems, numWorkers int) []int {
    jobs := make(chan int, numItems)
    results := make(chan int, numItems)
    
    // Producers
    for i := 0; i < numItems; i++ {
        jobs <- i
    }
    close(jobs)
    
    var wg sync.WaitGroup
    
    // Workers
    for w := 0; w < numWorkers; w++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for job := range jobs {
                results <- job * 2
            }
        }()
    }
    
    // Close results when all workers done
    go func() {
        wg.Wait()
        close(results)
    }()
    
    // Collect results
    output := make([]int, 0, numItems)
    for r := range results {
        output = append(output, r)
    }
    
    return output
}
