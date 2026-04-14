package problems

import "testing"

var testSetup bool

func TestMain(m *testing.M) {
    // Setup - runs once before all tests
    testSetup = true
    
    // Run all tests
    m.Run()
    
    // Teardown - runs once after all tests
    testSetup = false
}

func TestSetupDone(t *testing.T) {
    if !testSetup {
        t.Error("TestMain setup should have run")
    }
}
