package response

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v4"

	apperrors "go-backend-template/internal/shared/errors"
)

type Body struct {
	Success bool       `json:"success"`
	Message string     `json:"message"`
	Data    any        `json:"data,omitempty"`
	Meta    any        `json:"meta,omitempty"`
	Error   *ErrorBody `json:"error,omitempty"`
}

type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func Success(c echo.Context, message string, data any) error {
	return c.JSON(http.StatusOK, Body{Success: true, Message: message, Data: data})
}

func Created(c echo.Context, message string, data any) error {
	return c.JSON(http.StatusCreated, Body{Success: true, Message: message, Data: data})
}

func BadRequest(c echo.Context, message string) error {
	return Error(c, apperrors.ErrBadRequest.WithMessage(message))
}

func Unauthorized(c echo.Context, message string) error {
	return Error(c, apperrors.ErrUnauthorized.WithMessage(message))
}

func NotFound(c echo.Context, message string) error {
	return Error(c, apperrors.ErrNotFound.WithMessage(message))
}

func InternalError(c echo.Context, message string) error {
	return Error(c, apperrors.ErrInternal.WithMessage(message))
}

func Error(c echo.Context, err error) error {
	appErr := apperrors.From(err)
	if appErr == nil {
		appErr = apperrors.ErrInternal
	}

	return c.JSON(appErr.Status, Body{
		Success: false,
		Message: appErr.Message,
		Error: &ErrorBody{
			Code:    appErr.Code,
			Message: appErr.Message,
		},
	})
}

func HTTPErrorHandler(log *slog.Logger) echo.HTTPErrorHandler {
	return func(err error, c echo.Context) {
		if c.Response().Committed {
			return
		}

		var httpErr *echo.HTTPError
		if errors.As(err, &httpErr) {
			message, ok := httpErr.Message.(string)
			if !ok {
				message = http.StatusText(httpErr.Code)
			}
			err = apperrors.New("http_error", message, httpErr.Code)
		}

		if writeErr := Error(c, err); writeErr != nil {
			log.Error("write error response", "error", writeErr)
		}
	}
}
