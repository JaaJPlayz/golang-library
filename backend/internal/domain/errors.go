package domain

import "errors"

// Sentinel errors used to map failures to HTTP status codes centrally.
var (
	ErrNotFound          = errors.New("not found")
	ErrConflict          = errors.New("conflict")
	ErrInvalidInput      = errors.New("invalid input")
	ErrNoCopiesAvailable = errors.New("no copies available")
)

// Error carries a user-facing message while remaining matchable with errors.Is.
type Error struct {
	Kind    error
	Message string
}

func (e *Error) Error() string { return e.Message }

func (e *Error) Unwrap() error { return e.Kind }

func NotFound(message string) error {
	return &Error{Kind: ErrNotFound, Message: message}
}

func Conflict(message string) error {
	return &Error{Kind: ErrConflict, Message: message}
}

func Invalid(message string) error {
	return &Error{Kind: ErrInvalidInput, Message: message}
}

func NoCopiesAvailable(message string) error {
	return &Error{Kind: ErrNoCopiesAvailable, Message: message}
}
