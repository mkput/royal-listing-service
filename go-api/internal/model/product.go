package model

import "time"

type Bid struct {
	ID         int64     `json:"id"`
	ProductID  int64     `json:"-"`
	BidderName string    `json:"bidderName"`
	Amount     int64     `json:"amount"`
	CreatedAt  time.Time `json:"createdAt"`
}

type Product struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	StartingBid  int64     `json:"startingBid"`
	MinBidAmount int64     `json:"minBidAmount"`
	CreatedAt    time.Time `json:"createdAt"`
	BidHistory   []Bid     `json:"bidHistory"`
}

type BidHistory struct {
	ProductID int64 `json:"productId"`
	Bids      []Bid `json:"bids"`
}
