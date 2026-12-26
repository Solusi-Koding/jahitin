package services

import "fmt"

// UserError is safe to show to the person using the app; handlers turn it into a 422.
type UserError struct {
	Field   string
	Message string
}

func (e *UserError) Error() string { return e.Message }

func Problem(field, format string, args ...any) error {
	return &UserError{Field: field, Message: fmt.Sprintf(format, args...)}
}
