package handlers

import (
	"net/http"

	"github.com/CryptoSingh1337/beacon/server/internal/core/domain"
	"github.com/labstack/echo/v5"

	"github.com/CryptoSingh1337/beacon/server/internal/core/port"
)

type EvaluateRequest struct {
	Rule string         `json:"rule"`
	Data map[string]any `json:"data"`
}

type EvaluateResponse struct {
	Result bool `json:"result"`
}

type EvaluatorHandler struct {
	evaluator port.EvaluatorService
}

func NewEvaluatorHandler(evaluator port.EvaluatorService) *EvaluatorHandler {
	return &EvaluatorHandler{evaluator: evaluator}
}

func (h *EvaluatorHandler) Evaluate(c *echo.Context) error {
	var req EvaluateRequest
	if err := c.Bind(&req); err != nil {
		return ErrorResponse(c, http.StatusBadRequest, "invalid request body")
	}
	if req.Rule == "" {
		return ErrorResponse(c, http.StatusBadRequest, "rule is required")
	}

	query := domain.EvaluateQuery{Rule: req.Rule, Data: req.Data}
	result, err := h.evaluator.Evaluate(c.Request().Context(), query)
	if err != nil {
		return ErrorResponse(c, statusFor(err), err.Error())
	}

	return c.JSON(http.StatusOK, CreateResponse(EvaluateResponse{Result: result}, nil))
}
