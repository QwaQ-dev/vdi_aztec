package publisher

import "context"

type Update struct {
	FeedID   string
	Price    float64
	PriceInt string
	Reason   Reason
}

type Result struct {
	FeedID string
	Status string
	TxHash string
	Error  string
}

type Publisher interface {
	Publish(ctx context.Context, updates []Update) ([]Result, error)
}
