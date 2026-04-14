package problems

import "sync"

type Task struct {
    ID    int
    Value int
}

// FanOut distributes work across multiple workers
func FanOut(tasks []Task, numWorkers int) []int {
    taskCh := make(chan Task, len(tasks))
    resultCh := make(chan int, len(tasks))
    
    // Send all tasks
    for _, t := range tasks {
        taskCh <- t
    }
    close(taskCh)
    
    var wg sync.WaitGroup
    
    // Start workers
    for i := 0; i < numWorkers; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for task := range taskCh {
                resultCh <- task.Value * 2
            }
        }()
    }
    
    // Wait for all workers
    go func() {
        wg.Wait()
        close(resultCh)
    }()
    
    // Collect results
    results := make([]int, 0, len(tasks))
    for r := range resultCh {
        results = append(results, r)
    }
    
    return results
}
