package problems

// Circular Dependency - Why It's Not Allowed

// Imagine this scenario:
// Package A imports Package B
// Package B imports Package A

// When you import A:
// 1. A starts loading, needs B
// 2. B starts loading, needs A
// 3. A isn't done loading yet, but B needs it
// 4. Go can't resolve this - ERROR

// Solution: Restructure into a third package (C) that both depend on
// Or use interfaces for dependency inversion

/*
Example of PROHIBITED structure:

package main

import (
    "a"
    "b"
)

package a
import "b"

package b
import "a"
*/

// Valid structure: A and B both depend on shared interface in C
// This is dependency inversion principle in action
