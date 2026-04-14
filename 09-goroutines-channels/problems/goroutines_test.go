package problems

import "testing"

func TestProducerConsumer(t *testing.T) {
    results := ProducerConsumer(5, 2)
    if len(results) != 5 {
        t.Errorf("Expected 5 results, got %d", len(results))
    }
}

func TestPipeline(t *testing.T) {
    result := Sum(Double(Generate(5)))
    expected := (1 + 2 + 3 + 4 + 5) * 2
    if result != expected {
        t.Errorf("Pipeline = %d, want %d", result, expected)
    }
}
