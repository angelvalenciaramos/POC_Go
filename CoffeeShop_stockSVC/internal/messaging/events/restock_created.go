package events

import "time"

type RestockCreatedEvent struct {
	RestockID      int64     `json:"restockId"`
	IngredientID   int64     `json:"ingredientId"`
	IngredientName string    `json:"ingredientName"`
	Quantity       int       `json:"quantity"`
	UnitCost       float64   `json:"unitCost"`
	RestockedAt    time.Time `json:"restockedAt"`
}
