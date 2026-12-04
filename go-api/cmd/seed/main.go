package main

import (
	"context"
	"errors"
	"flag"
	"log"

	"github.com/mkput/royal-listing-service/go-api/internal/config"
	"github.com/mkput/royal-listing-service/go-api/internal/database"
	"github.com/mkput/royal-listing-service/go-api/internal/seeder"
)

func main() {
	reset := flag.Bool("reset", false, "delete all products and bids before seeding")
	flag.Parse()

	cfg := config.Load()
	ctx := context.Background()

	db, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer db.Close()

	res, err := seeder.New(db).Run(ctx, *reset)
	if errors.Is(err, seeder.ErrAlreadySeeded) {
		log.Printf("skipped: %v (run with -reset to wipe and reseed)", err)
		return
	}
	if err != nil {
		log.Fatalf("seed: %v", err)
	}

	log.Printf("seeded %d products and %d bids", res.Products, res.Bids)
}
