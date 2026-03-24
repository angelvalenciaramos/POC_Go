package events

type StockLowEvent struct {
	IngredientID   int64  `json:"ingredientId"`
	IngredientName string `json:"ingredientName"`
	CurrentLevel   int    `json:"currentLevel"`
	MinThreshold   int    `json:"minThreshold"`
}
