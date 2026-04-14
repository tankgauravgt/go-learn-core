# Module 09: Goroutines & Channels

## What You'll Learn

### goroutine

Lightweight thread managed by Go runtime:

```go
go f(x, y)  // starts new goroutine
```

### Channel Basics

```go
ch := make(chan int)  // unbuffered
ch := make(chan int, 10)  // buffered

ch <- 42    // send
v := <-ch   // receive
close(ch)   // close channel
```

### Unbuffered vs Buffered

- **Unbuffered:** Send blocks until receive. Zero capacity.
- **Buffered:** Send blocks only when full. Non-zero capacity.

### Range and Close

```go
for v := range ch {
    fmt.Println(v)
}
// Channel must be closed for range to stop

// Or check with comma-ok:
v, ok := <-ch
if !ok {
    // channel closed
}
```

### Select

Wait on multiple channels:

```go
select {
case v := <-ch1:
    fmt.Println("received from ch1:", v)
case ch2 <- 42:
    fmt.Println("sent to ch2")
case <-time.After(time.Second):
    fmt.Println("timeout")
}
```

### Deadlock

Goroutines waiting forever:

```go
ch := make(chan int)
ch <- 42  // BLOCKS forever - no one receiving
```

### Nil Channel

```go
var ch chan int  // nil channel - send/receive block forever!
```

Never close a nil channel.

## Problems (10+ Questions)

### Q1: Basic goroutine
**File:** `problems/q1_basic_goroutine.go`

Launch goroutines and wait for completion with sync.WaitGroup.

### Q2: Unbuffered Channel
**File:** `problems/q2_unbuffered.go`

Send and receive on unbuffered channel. Demonstrate blocking.

### Q3: Buffered Channel
**File:** `problems/q3_buffered.go`

Send multiple values to buffered channel without blocking.

### Q4: Select Basics
**File:** `problems/q4_select.go`

Use select to implement a timeout.

### Q5: Fan-Out Pattern
**File:** `problems/q5_fanout.go`

Distribute work across multiple goroutines.

### Q6: Fan-In Pattern
**File:** `problems/q6_fanin.go`

Merge multiple channels into one.

### Q7: Channel Direction
**File:** `problems/q7_channel_dir.go`

Use send-only and receive-only channel parameters.

### Q8: Deadlock Detection
**File:** `problems/q8_deadlock.go`

Create scenarios that demonstrate different deadlock patterns.

### Q9: Nil Channel
**File:** `problems/q9_nil_channel.go`

Show what happens with nil channels in select.

### Q10: Producer-Consumer
**File:** `problems/q10_producer_consumer.go`

Classic producer-consumer with channels.

### Q11: Pipeline
**File:** `problems/q11_pipeline.go`

Chain goroutines in a pipeline.

## Test Cases

```go
func TestPipeline(t *testing.T) {
    // Setup pipeline: generate -> double -> sum
    // Verify final output
}
```
