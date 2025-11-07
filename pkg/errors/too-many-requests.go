package errors

import (
	"fmt"
)

type TooManyRequests struct {
	Err GenericError
}

func (e *TooManyRequests) Error() string {
	return fmt.Sprintf("%s", e.Err.Message)
}

func NewTooManyRequestsError() *TooManyRequests {
	return &TooManyRequests{
		GenericError{},
	}
}

func IsTooManyRequestsError(e error) bool {
	_, ok := e.(*TooManyRequests)
	if !ok {
		return false
	}
	return true
}
