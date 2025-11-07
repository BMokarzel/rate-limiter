package errors

import (
	"fmt"
)

type NotFound struct {
	Err GenericError
}

func (e *NotFound) Error() string {
	return fmt.Sprintf("%s", e.Err.Message)
}

func NewNotFoundError() *NotFound {
	return &NotFound{
		GenericError{},
	}
}

func IsNotFoundError(e error) bool {
	_, ok := e.(*NotFound)
	return ok
}
