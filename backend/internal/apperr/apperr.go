// Package apperr defines typed errors that services return and handlers map to HTTP status.
package apperr

import "errors"

var (
	ErrNotFound     = errors.New("resource not found")
	ErrConflict     = errors.New("conflict")           // e.g. duplicate SKU -> 409
	ErrValidation   = errors.New("validation failed")  // bad input reaching service -> 422
	ErrInsufficient = errors.New("insufficient stock") // negative stock -> 422
	ErrUnauthorized = errors.New("unauthorized")       // bad credentials -> 401
)

// Wrap attaches a human message to a sentinel error while keeping errors.Is working.
type wrapped struct {
	base error
	msg  string
}

func (w wrapped) Error() string { return w.msg }
func (w wrapped) Unwrap() error { return w.base }

func Wrap(base error, msg string) error { return wrapped{base: base, msg: msg} }
