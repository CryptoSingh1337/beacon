package handlers

import "github.com/labstack/echo/v5"

type Response[T any] struct {
	Data  T      `json:"data"`
	Error *Error `json:"error"`
}

type Error struct {
	Message string `json:"message"`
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

func errorResponse(c *echo.Context, status int, message string) error {
	return c.JSON(status, CreateResponse[any](nil, NewError(message)))
}
