package problems

import "io"

// ReadWriter - composed from Reader and Writer
type ReadWriter interface {
    Reader
    Writer
}

// Reader interface
type Reader interface {
    Read([]byte) (int, error)
}

// Writer interface
type Writer interface {
    Write([]byte) (int, error)
}

// Both combined - ReadWriter has Read() and Write()
