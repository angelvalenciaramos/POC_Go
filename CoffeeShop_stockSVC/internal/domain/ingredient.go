package domain

import "time"

type Ingredient struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Unit      string    `json:"unit"`     // KG, GRAMS, LITRES, ML, UNITS
	Category  string    `json:"category"` // coffee, dairy, syrup, packaging
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
