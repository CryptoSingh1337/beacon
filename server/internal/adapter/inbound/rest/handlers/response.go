package handlers

import "github.com/labstack/echo/v5"

type Response[T any] struct {
	Data  T      `json:"data,omitempty"`
	Error *Error `json:"error,omitempty"`
}

type Error struct {
	Message string `json:"message,omitempty"`
}

func NewError(message string) *Error {
	return &Error{Message: message}
}

func CreateResponse[T any](data T, err *Error) Response[T] {
	if err != nil {
		return Response[T]{
			Error: err,
		}
	}
	return Response[T]{
		Data: data,
	}
}

func ErrorResponse(c *echo.Context, status int, message string) error {
	return c.JSON(status, CreateResponse[any](nil, NewError(message)))
}
