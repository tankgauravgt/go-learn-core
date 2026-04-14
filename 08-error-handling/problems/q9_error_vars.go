package problems

import "errors"

// Package-level error variables
var (
    // General errors
    ErrGeneral = errors.New("general error")
    
    // Database errors
    ErrDBConnection = errors.New("database: connection failed")
    ErrDBQuery      = errors.New("database: query failed")
    
    // HTTP errors
    ErrHTTPNotFound   = errors.New("http: not found")
    ErrHTTPBadRequest = errors.New("http: bad request")
)

// ErrorFromCode returns appropriate error
func ErrorFromCode(code int) error {
    switch code {
    case 404:
        return ErrHTTPNotFound
    case 400:
        return ErrHTTPBadRequest
    default:
        return ErrGeneral
    }
}
