package cache

import (
	"context"

	"github.com/coffeeshop/stock-service/internal/domain"
)

type StockCache interface {
	// Get retrieves a stock level from Redis by ingredient ID
	// Returns nil, nil if the key doesn't exist (cache miss)
	Get(ctx context.Context, ingredientID int64) (*domain.StockLevel, error)

	// Set stores a stock level in Redis by ingredient ID
	// No TTL — stock levels are invalidated by events, not by time
	Set(ctx context.Context, stockLevel *domain.StockLevel) error

	// Delete removes a stock level from Redis
	// Called when an ingredient is deactivated
	Delete(ctx context.Context, ingredientID int64) error

	// GetAll retrieves all stock levels from Redis
	// Returns nil, nil if cache is empty (cold start)
	GetAll(ctx context.Context) ([]domain.StockLevel, error)

	// SetAll stores all stock levels in Redis at once
	// Called on service startup to warm up the cache from PostgreSQL
	SetAll(ctx context.Context, stockLevels []domain.StockLevel) error
}
