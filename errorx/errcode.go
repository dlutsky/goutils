package errorx

import (
	"fmt"
	"net/http"
)

type ErrorCode int

const (
	ErrInvalidInput ErrorCode = 1
	ErrUnauthorized ErrorCode = 2
	ErrNotFound     ErrorCode = 3
	ErrConflict     ErrorCode = 4
	ErrInternal     ErrorCode = 5
)

func (e ErrorCode) Error() string {
	return fmt.Sprintf("[%s]", e.Name())
}

func (e ErrorCode) Name() string {
	if msg, ok := codeNames[e]; ok {
		return msg
	}
	return "unknown error"
}

func (e ErrorCode) HTTPStatus() int {
	if status, ok := codeToHTTPStatus[e]; ok {
		return status
	}
	return http.StatusInternalServerError
}

var codeNames = map[ErrorCode]string{
	ErrInvalidInput: "INVALID_INPUT",
	ErrUnauthorized: "UNAUTHORIZED",
	ErrNotFound:     "NOT_FOUND",
	ErrConflict:     "CONFLICT",
	ErrInternal:     "INTERNAL",
}

var codeToHTTPStatus = map[ErrorCode]int{
	ErrInvalidInput: http.StatusBadRequest,
	ErrUnauthorized: http.StatusUnauthorized,
	ErrNotFound:     http.StatusNotFound,
	ErrConflict:     http.StatusConflict,
	ErrInternal:     http.StatusInternalServerError,
}
