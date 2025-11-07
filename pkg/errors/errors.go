package errors

import "fmt"

type GenericError struct {
	Message string `json:"message"`
}

func (e *GenericError) Error() string {
	return fmt.Sprintf("%s", e.Message)
}

func New(msg string) *GenericError {
	return &GenericError{
		Message: msg,
	}
}
