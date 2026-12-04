package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"github.com/mkput/royal-listing-service/go-api/internal/config"
	"github.com/mkput/royal-listing-service/go-api/internal/database"
	"github.com/mkput/royal-listing-service/go-api/internal/handler"
	"github.com/mkput/royal-listing-service/go-api/internal/repository"
	"github.com/mkput/royal-listing-service/go-api/internal/router"
	"github.com/mkput/royal-listing-service/go-api/internal/service"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer db.Close()

	productRepo := repository.NewProductRepository(db)
	productSvc := service.NewProductService(productRepo)

	app := fiber.New(fiber.Config{AppName: "royal-listing-service"})
	app.Use(recover.New(), logger.New())

	router.Register(app, handler.NewHealthHandler(db), handler.NewProductHandler(productSvc))

	app.Use(func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "route not found"})
	})

	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
		<-quit
		_ = app.Shutdown()
	}()

	log.Printf("listening on :%s", cfg.Port)
	if err := app.Listen(":" + cfg.Port); err != nil {
		log.Fatalf("server: %v", err)
	}
}
