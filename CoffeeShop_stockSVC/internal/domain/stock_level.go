// =============================================================================
// internal/domain/stock_level.go
// =============================================================================
package domain

import "time"

type StockLevel struct {
	ID            int64      `json:"id"`
	IngredientID  int64      `json:"ingredient_id"`
	Quantity      int        `json:"quantity"`
	MinThreshold  int        `json:"min_threshold"`
	LastSaleAt    *time.Time `json:"last_sale_at"`    // pointer — nullable
	LastRestockAt *time.Time `json:"last_restock_at"` // pointer — nullable
	UpdatedAt     time.Time  `json:"updated_at"`

	// Joined field — populated when we JOIN ingredients
	// Not stored in stock_levels table, filled at query time
	IngredientName string `json:"ingredient_name,omitempty"`
	Unit           string `json:"unit,omitempty"`
}

// IsLow returns true if quantity is below the minimum threshold
// Business logic lives in the domain — same as a domain method in DDD
func (s *StockLevel) IsLow() bool {
	return s.Quantity < s.MinThreshold
}
