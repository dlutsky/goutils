package errorx

import "fmt"

func NewStructuredError(code ErrorCode, message string) *StructuredError {
	return &StructuredError{
		Code:    code,
		Message: message,
	}
}

func WrapStructuredError(code ErrorCode, message string, err error) *StructuredError {
	return &StructuredError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

type StructuredError struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
	Err     error     `json:"-"`
}

func (e *StructuredError) Error() string {
	return fmt.Sprintf("[%s] %s: %v", e.Code.Name(), e.Message, e.Err)
}

func (e *StructuredError) Is(target error) bool {
	if target == nil {
		return e == nil
	}
	if x, ok := target.(ErrorCode); ok {
		return e.Code == x
	}
	if x, ok := target.(*StructuredError); ok {
		return e.Code == x.Code
	}
	return false
}

func (e *StructuredError) Unwrap() error {
	return e.Err
}

func (e *StructuredError) HTTPStatus() int {
	return e.Code.HTTPStatus()
}
