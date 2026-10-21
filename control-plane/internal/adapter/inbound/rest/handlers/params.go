package handlers

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v5"
)

func IdParam(c *echo.Context, name string) (uint64, error) {
	id, err := strconv.ParseUint(c.Param(name), 10, 64)
	if err != nil || id == 0 {
		return 0, echo.NewHTTPError(http.StatusBadRequest, "invalid "+name)
	}
	return id, nil
}
