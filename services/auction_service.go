package services

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"

	"auctionsimulator/models"
	"auctionsimulator/utils"
)

// RunAuction handles one auction with bidders
func RunAuction(ctx context.Context, auctionID, bidders int, attrs []string) models.AuctionResult {
	start := time.Now()
	bidsCh := make(chan models.Bid, bidders)
	var wg sync.WaitGroup

	wg.Add(bidders)
	for b := 0; b < bidders; b++ {
		go func(bidderID int) {
			defer wg.Done()
			delay := time.Duration(rand.Intn(700)+50) * time.Millisecond
			select {
			case <-ctx.Done():
				return
			case <-time.After(delay):
				if rand.Float64() < 0.6 {
					bid := models.Bid{
						BidderID: bidderID,
						Amount:   10 + rand.Float64()*990,
						Time:     time.Now(),
					}
					select {
					case bidsCh <- bid:
					case <-ctx.Done():
						return
					}
				}
			}
		}(b)
	}

	var highest models.Bid
	totalBids := 0

loop:
	for {
		select {
		case <-ctx.Done():
			break loop
		case b := <-bidsCh:
			totalBids++
			if b.Amount > highest.Amount {
				highest = b
			}
		default:
			time.Sleep(20 * time.Millisecond)
		}
	}

	go func() {
		wg.Wait()
		close(bidsCh)
	}()

	duration := time.Since(start)
	return models.AuctionResult{
		AuctionID:  auctionID,
		WinnerID:   highest.BidderID,
		WinnerBid:  highest.Amount,
		TotalBids:  totalBids,
		DurationMs: duration.Milliseconds(),
		StartedAt:  start.Format(time.RFC3339Nano),
		ClosedAt:   time.Now().Format(time.RFC3339Nano),
	}
}

// Simulate multiple auctions concurrently
func SimulateAuctions(auctions, bidders int, timeout time.Duration) models.SimResult {
	start := time.Now()
	attrs := generateAttributes()
	resultsCh := make(chan models.AuctionResult, auctions)
	var wg sync.WaitGroup
	wg.Add(auctions)

	for i := 0; i < auctions; i++ {
		go func(aid int) {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(context.Background(), timeout)
			defer cancel()
			result := RunAuction(ctx, aid, bidders, attrs)
			resultsCh <- result
		}(i + 1)
	}

	go func() {
		wg.Wait()
		close(resultsCh)
	}()

	var results []models.AuctionResult
	totalBids := 0
	for r := range resultsCh {
		results = append(results, r)
		totalBids += r.TotalBids
	}

	end := time.Now()

	return models.SimResult{
		AuctionsCount:      auctions,
		BiddersCount:       bidders,
		TotalDurationMs:    end.Sub(start).Milliseconds(),
		PerAuctionResults:  results,
		ResourceNormalized: utils.ResourceNormalize(),
		StartedAt:          start.Format(time.RFC3339Nano),
		CompletedAt:        end.Format(time.RFC3339Nano),
		TotalBidsCollected: totalBids,
	}
}

// helper to generate 20 dummy attributes
func generateAttributes() []string {
	attrs := make([]string, 20)
	for i := range attrs {
		attrs[i] = fmt.Sprintf("attr_%02d", i+1)
	}
	return attrs
}
