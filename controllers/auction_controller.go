package controllers

import (
	"net/http"
	"strconv"
	"time"

	"auctionsimulator/services"

	"github.com/labstack/echo/v4"
)

func SimulateAuction(c echo.Context) error {
	auctions := getIntParam(c, "auctions", 40)
	bidders := getIntParam(c, "bidders", 100)
	timeoutStr := c.QueryParam("auction_timeout")
	timeout := 3 * time.Second

	if timeoutStr != "" {
		if d, err := time.ParseDuration(timeoutStr); err == nil {
			timeout = d
		}
	}

	result := services.SimulateAuctions(auctions, bidders, timeout)
	return c.JSON(http.StatusOK, result)
}

func getIntParam(c echo.Context, name string, defaultVal int) int {
	if s := c.QueryParam(name); s != "" {
		if v, err := strconv.Atoi(s); err == nil && v > 0 {
			return v
		}
	}
	return defaultVal
}
