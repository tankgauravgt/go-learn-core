package problems

import "testing"

func TestPublicPrivate(t *testing.T) {
    if PublicFunction() != 42 {
        t.Error("PublicFunction failed")
    }
    if PublicVar != 42 {
        t.Error("PublicVar failed")
    }
}

func TestInitialized(t *testing.T) {
    if !IsInitialized() {
        t.Error("IsInitialized should be true after init")
    }
}
