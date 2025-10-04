package routes

import (
	"auctionsimulator/controllers"

	"github.com/labstack/echo/v4"
)

func AuctionRoutes(e *echo.Echo) {
	e.GET("/simulate", controllers.SimulateAuction)

}
