package problems

import "testing"

// Storage interface
type Storage interface {
    Get(key string) (string, error)
    Set(key, value string) error
}

// MockStorage - test double
type MockStorage struct {
    data map[string]string
}

func NewMockStorage() *MockStorage {
    return &MockStorage{data: make(map[string]string)}
}

func (m *MockStorage) Get(key string) (string, error) {
    v, ok := m.data[key]
    if !ok {
        return "", errors.New("not found")
    }
    return v, nil
}

func (m *MockStorage) Set(key, value string) error {
    m.data[key] = value
    return nil
}

import "errors"

func TestWithMock(t *testing.T) {
    storage := NewMockStorage()
    
    // Test Set
    err := storage.Set("name", "Alice")
    if err != nil {
        t.Error("Set failed")
    }
    
    // Test Get
    v, err := storage.Get("name")
    if err != nil {
        t.Error("Get failed")
    }
    if v != "Alice" {
        t.Errorf("Get = %q, want %q", v, "Alice")
    }
}
