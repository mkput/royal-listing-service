package seeder

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mkput/royal-listing-service/go-api/migrations"
)

var ErrAlreadySeeded = errors.New("database already has products")

type productSeed struct {
	Name         string
	Description  string
	StartingBid  int64
	MinBidAmount int64
	BidCount     int
}

var products = []productSeed{
	{"Vintage Rolex Submariner 5513", "1968 reference 5513, matte dial, fully serviced in 2025. Box and papers included.", 150_000_000, 5_000_000, 5},
	{"Royal Enfield Classic 350 (1972)", "Restored classic motorcycle, original engine, documents complete.", 45_000_000, 1_000_000, 4},
	{"Batik Tulis Lasem Antique Cloth", "Hand-drawn batik from the 1930s, natural dyes, museum-grade condition.", 12_000_000, 500_000, 3},
	{"Signed Gibson Les Paul Standard", "2019 Les Paul Standard signed by the band, certificate of authenticity.", 60_000_000, 2_000_000, 6},
	{"Keris Pusaka Majapahit Era", "Ceremonial keris with pamor pattern, carved wooden sheath, provenance letter included.", 35_000_000, 1_500_000, 2},
	{"Leica M6 Classic Film Camera", "1986 Leica M6 with Summicron 50mm f/2, light meter working, minimal brassing.", 55_000_000, 1_000_000, 4},
	{"Affandi Oil Painting Study", "Small expressionist oil on canvas, signed, with gallery certificate.", 250_000_000, 10_000_000, 3},
	{"Mercedes-Benz W123 230E (1983)", "Original paint, 98,000 km, full service history, Jakarta registration.", 180_000_000, 5_000_000, 0},
}

var bidders = []string{"andi", "budi", "citra", "dewi", "eko", "fajar", "gita", "hadi"}

type Result struct {
	Products int
	Bids     int
}

type Seeder struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Seeder {
	return &Seeder{db: db}
}

// Run creates the tables if needed, then inserts products and a valid bid
// history for each one inside a single transaction. Without reset it refuses
// to touch a database that already has products; with reset it truncates both
// tables first.
func (s *Seeder) Run(ctx context.Context, reset bool) (Result, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return Result{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, migrations.Schema); err != nil {
		return Result{}, fmt.Errorf("create schema: %w", err)
	}

	if reset {
		if _, err := tx.Exec(ctx, `TRUNCATE bids, products RESTART IDENTITY`); err != nil {
			return Result{}, fmt.Errorf("truncate: %w", err)
		}
	} else {
		var count int
		if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM products`).Scan(&count); err != nil {
			return Result{}, fmt.Errorf("count products: %w", err)
		}
		if count > 0 {
			return Result{}, ErrAlreadySeeded
		}
	}

	// Fixed seed so every run produces the same amounts and bidders.
	rng := rand.New(rand.NewPCG(42, 0))
	now := time.Now().UTC().Truncate(time.Minute)

	var res Result
	for i, p := range products {
		createdAt := now.Add(-time.Duration(len(products)-i) * 24 * time.Hour)

		var productID int64
		err := tx.QueryRow(ctx, `
			INSERT INTO products (name, description, starting_bid, min_bid_amount, created_at)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING id`,
			p.Name, p.Description, p.StartingBid, p.MinBidAmount, createdAt,
		).Scan(&productID)
		if err != nil {
			return Result{}, fmt.Errorf("insert product %q: %w", p.Name, err)
		}
		res.Products++

		n, err := insertBids(ctx, tx, rng, productID, p, createdAt)
		if err != nil {
			return Result{}, err
		}
		res.Bids += n
	}

	if err := tx.Commit(ctx); err != nil {
		return Result{}, fmt.Errorf("commit: %w", err)
	}
	return res, nil
}

// insertBids generates ascending bids: each one beats the previous highest by
// 1-3x the product's minimum increment, and the same bidder never bids twice
// in a row.
func insertBids(ctx context.Context, tx pgx.Tx, rng *rand.Rand, productID int64, p productSeed, createdAt time.Time) (int, error) {
	amount := p.StartingBid
	at := createdAt
	lastBidder := ""

	for j := 0; j < p.BidCount; j++ {
		amount += p.MinBidAmount * int64(1+rng.IntN(3))
		at = at.Add(time.Duration(20+rng.IntN(180)) * time.Minute)

		bidder := bidders[rng.IntN(len(bidders))]
		for bidder == lastBidder {
			bidder = bidders[rng.IntN(len(bidders))]
		}
		lastBidder = bidder

		_, err := tx.Exec(ctx, `
			INSERT INTO bids (product_id, bidder_name, amount, created_at)
			VALUES ($1, $2, $3, $4)`,
			productID, bidder, amount, at,
		)
		if err != nil {
			return 0, fmt.Errorf("insert bid for product %d: %w", productID, err)
		}
	}
	return p.BidCount, nil
}
