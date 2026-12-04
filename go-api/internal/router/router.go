package router

import (
	"github.com/gofiber/fiber/v2"

	"github.com/mkput/royal-listing-service/go-api/internal/handler"
)

func Register(app *fiber.App, health *handler.HealthHandler, products *handler.ProductHandler) {
	app.Get("/health", health.Check)

	api := app.Group("/api/khawarilapitest")
	api.Get("/products", products.List)
	api.Get("/products/:id/bid-history", products.BidHistory)
}
