package errors

import (
	"errors"
	"fmt"
)

type BadRequest struct {
	Err GenericError
}

func (e *BadRequest) Error() string {
	return fmt.Sprintf("%s", e.Err.Message)
}

func NewBadRequestError() *BadRequest {
	return &BadRequest{
		GenericError{},
	}
}

func IsBadRequestError(e error) bool {
	if errors.Is(e, &BadRequest{}) {
		return true
	}
	return false
}
