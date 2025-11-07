package errors

import (
	"errors"
	"fmt"
)

type InternalServerError struct {
	Err GenericError
}

func (e *InternalServerError) Error() string {
	return fmt.Sprintf("%s", e.Err.Message)
}

func NewInternalServerError() *InternalServerError {
	return &InternalServerError{
		GenericError{},
	}
}

func IsInternalServerError(e error) bool {
	if errors.Is(e, &InternalServerError{}) {
		return true
	}
	return false
}
