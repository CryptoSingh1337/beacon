package handler

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"

	evalengine "github.com/CryptoSingh1337/beacon/evaluation-engine"
	apiutils "github.com/CryptoSingh1337/beacon/server/internal/api/utils"
)

type EvaluateRequest struct {
	Rule string         `json:"rule"`
	Data map[string]any `json:"data"`
}

type EvaluateResponse struct {
	Result bool `json:"result"`
}

type EvaluatorHandler struct {
	engine *evalengine.EvaluationEngine
}

func NewEvaluatorHandler(engine *evalengine.EvaluationEngine) *EvaluatorHandler {
	return &EvaluatorHandler{engine: engine}
}

func (h *EvaluatorHandler) Evaluate(c echo.Context) error {
	var req EvaluateRequest
	if err := c.Bind(&req); err != nil {
		return errorResponse(c, http.StatusBadRequest, "invalid request body")
	}
	if req.Rule == "" {
		return errorResponse(c, http.StatusBadRequest, "rule is required")
	}

	result, err := h.engine.Evaluate(req.Rule, req.Data)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, evalengine.ErrSyntax) {
			status = http.StatusBadRequest
		} else if errors.Is(err, evalengine.ErrUnknownIdentifier) || errors.Is(err, evalengine.ErrTypeMismatch) {
			status = http.StatusUnprocessableEntity
		}
		return errorResponse(c, status, err.Error())
	}

	return c.JSON(http.StatusOK, apiutils.CreateResponse(EvaluateResponse{Result: result}, nil))
}

func errorResponse(c echo.Context, status int, message string) error {
	return c.JSON(status, apiutils.CreateResponse[any](nil, apiutils.NewError(message)))
}
