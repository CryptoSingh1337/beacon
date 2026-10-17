package domain

import "errors"

var (
	ErrInvalidRule = errors.New("invalid rule")
	ErrInvalidData = errors.New("data does not fit rule")
)
