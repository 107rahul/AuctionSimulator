package models

import "time"

type Bid struct {
	BidderID int
	Amount   float64
	Time     time.Time
}

type AuctionResult struct {
	AuctionID  int     `json:"auction_id"`
	WinnerID   int     `json:"winner_id"`
	WinnerBid  float64 `json:"winner_bid"`
	TotalBids  int     `json:"total_bids"`
	DurationMs int64   `json:"duration_ms"`
	ClosedAt   string  `json:"closed_at"`
	StartedAt  string  `json:"started_at"`
}

type SimResult struct {
	AuctionsCount      int             `json:"auctions_count"`
	BiddersCount       int             `json:"bidders_count"`
	TotalDurationMs    int64           `json:"total_duration_ms"`
	PerAuctionResults  []AuctionResult `json:"per_auction_results"`
	ResourceNormalized string          `json:"resource_normalized"`
	StartedAt          string          `json:"started_at"`
	CompletedAt        string          `json:"completed_at"`
	TotalBidsCollected int             `json:"total_bids_collected"`
}
