package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mkput/royal-listing-service/go-api/internal/model"
)

type ProductRepository struct {
	db *pgxpool.Pool
}

func NewProductRepository(db *pgxpool.Pool) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) FindAll(ctx context.Context) ([]model.Product, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, name, COALESCE(description, ''), starting_bid, min_bid_amount, created_at
		FROM products
		ORDER BY id`)
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.Product, error) {
		var p model.Product
		err := row.Scan(&p.ID, &p.Name, &p.Description, &p.StartingBid, &p.MinBidAmount, &p.CreatedAt)
		return p, err
	})
}

func (r *ProductRepository) Exists(ctx context.Context, id int64) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM products WHERE id = $1)`, id).Scan(&exists)
	return exists, err
}

func (r *ProductRepository) FindBidsByProductIDs(ctx context.Context, ids []int64) ([]model.Bid, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, product_id, bidder_name, amount, created_at
		FROM bids
		WHERE product_id = ANY($1)
		ORDER BY created_at DESC`, ids)
	if err != nil {
		return nil, err
	}
	return collectBids(rows)
}

func (r *ProductRepository) FindBidsByProductID(ctx context.Context, id int64) ([]model.Bid, error) {
	return r.FindBidsByProductIDs(ctx, []int64{id})
}

func collectBids(rows pgx.Rows) ([]model.Bid, error) {
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.Bid, error) {
		var b model.Bid
		err := row.Scan(&b.ID, &b.ProductID, &b.BidderName, &b.Amount, &b.CreatedAt)
		return b, err
	})
}
