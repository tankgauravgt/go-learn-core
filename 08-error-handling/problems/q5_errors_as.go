package problems

import "fmt"
import "errors"

// QueryError - error with query info
type QueryError struct {
    Query string
    Err   error
}

func (e *QueryError) Error() string {
    return fmt.Sprintf("query %q: %v", e.Query, e.Err)
}

func (e *QueryError) Unwrap() error {
    return e.Err
}

// WrapQuery wraps an error with query context
func WrapQuery(query string, err error) error {
    return &QueryError{Query: query, Err: err}
}

// UnwrapQuery extracts QueryError if present
func UnwrapQuery(err error) (*QueryError, bool) {
    var qe *QueryError
    if errors.As(err, &qe) {
        return qe, true
    }
    return nil, false
}
