package handlers

import (
	"math"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v5"
)

func IdParam(c *echo.Context, name string) (uint64, error) {
	return parseId(c.Param(name), name)
}

func parseId(value string, name string) (uint64, error) {
	id, err := strconv.ParseUint(value, 10, 64)
	if err != nil || id == 0 || id > math.MaxInt64 {
		return 0, echo.NewHTTPError(http.StatusBadRequest, "invalid "+name)
	}
	return id, nil
}
