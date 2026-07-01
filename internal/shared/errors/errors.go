package errors

import (
	stderrors "errors"
	"net/http"
)

type AppError struct {
	Code    string
	Message string
	Status  int
	Err     error
}

func New(code, message string, status int) *AppError {
	return &AppError{Code: code, Message: message, Status: status}
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func (e *AppError) WithMessage(message string) *AppError {
	copy := *e
	copy.Message = message
	return &copy
}

func (e *AppError) WithError(err error) *AppError {
	copy := *e
	copy.Err = err
	return &copy
}

func From(err error) *AppError {
	if err == nil {
		return nil
	}

	var appErr *AppError
	if stderrors.As(err, &appErr) {
		return appErr
	}

	return ErrInternal.WithError(err)
}

var (
	ErrBadRequest   = New("bad_request", "bad request", http.StatusBadRequest)
	ErrUnauthorized = New("unauthorized", "unauthorized", http.StatusUnauthorized)
	ErrForbidden    = New("forbidden", "forbidden", http.StatusForbidden)
	ErrNotFound     = New("not_found", "not found", http.StatusNotFound)
	ErrInternal     = New("internal_error", "internal server error", http.StatusInternalServerError)
)
