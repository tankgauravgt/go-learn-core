package problems

import "errors"

// Predefined sentinel errors
var (
    ErrUserNotFound   = errors.New("user not found")
    ErrInvalidToken   = errors.New("invalid token")
    ErrPermissionDenied = errors.New("permission denied")
)

// GetUser returns error based on id
func GetUser(id string) (string, error) {
    if id == "unknown" {
        return "", ErrUserNotFound
    }
    if id == "invalid" {
        return "", ErrInvalidToken
    }
    return "user:" + id, nil
}
