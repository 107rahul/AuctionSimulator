package main

import (
	"fmt"

	"auctionsimulator/routes"

	"github.com/labstack/echo/v4"
)

func main() {
	e := echo.New()
	routes.AuctionRoutes(e)
	fmt.Println("Server started at :8080")
	e.Logger.Fatal(e.Start(":8080"))
}
