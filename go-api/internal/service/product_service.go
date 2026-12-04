package service

import (
	"context"
	"errors"

	"github.com/mkput/royal-listing-service/go-api/internal/model"
	"github.com/mkput/royal-listing-service/go-api/internal/repository"
)

var ErrProductNotFound = errors.New("product not found")

type ProductService struct {
	repo *repository.ProductRepository
}

func NewProductService(repo *repository.ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

// ListProducts returns all products with their bid history attached,
// using two queries instead of one bid query per product.
func (s *ProductService) ListProducts(ctx context.Context) ([]model.Product, error) {
	products, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	if len(products) == 0 {
		return []model.Product{}, nil
	}

	ids := make([]int64, len(products))
	for i, p := range products {
		ids[i] = p.ID
	}

	bids, err := s.repo.FindBidsByProductIDs(ctx, ids)
	if err != nil {
		return nil, err
	}

	byProduct := make(map[int64][]model.Bid, len(products))
	for _, b := range bids {
		byProduct[b.ProductID] = append(byProduct[b.ProductID], b)
	}

	for i := range products {
		products[i].BidHistory = byProduct[products[i].ID]
		if products[i].BidHistory == nil {
			products[i].BidHistory = []model.Bid{}
		}
	}

	return products, nil
}

func (s *ProductService) GetBidHistory(ctx context.Context, productID int64) (model.BidHistory, error) {
	exists, err := s.repo.Exists(ctx, productID)
	if err != nil {
		return model.BidHistory{}, err
	}
	if !exists {
		return model.BidHistory{}, ErrProductNotFound
	}

	bids, err := s.repo.FindBidsByProductID(ctx, productID)
	if err != nil {
		return model.BidHistory{}, err
	}

	return model.BidHistory{ProductID: productID, Bids: bids}, nil
}
