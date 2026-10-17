package handlers

import (
	"errors"
	"net/http"

	"github.com/CryptoSingh1337/beacon/server/internal/core/domain"
)

func statusFor(err error) int {
	switch {
	case errors.Is(err, domain.ErrInvalidRule):
		return http.StatusBadRequest
	case errors.Is(err, domain.ErrInvalidData):
		return http.StatusUnprocessableEntity
	}
	return http.StatusInternalServerError
}
