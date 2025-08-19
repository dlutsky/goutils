package errorx

import (
	"errors"
	"net/http"
)

func HTTPStatus(err error) int {
	if err == nil {
		return http.StatusOK
	}
	for {
		if x, ok := err.(interface{ HTTPStatus() int }); ok {
			return x.HTTPStatus()
		}
		if err = errors.Unwrap(err); err == nil {
			return http.StatusInternalServerError
		}
	}
}
