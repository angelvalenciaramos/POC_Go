package events

import (
	"time"
)

type SaleCreatedEvent struct {
	SaleID      int64             `json:"saleId"`
	EmployeeID  int64             `json:"employeeId"`
	Items       []SaleCreatedItem `json:"items"`
	TotalAmount float64           `json:"totalAmount"`
	SoldAt      time.Time         `json:"soldAt"`
}

type SaleCreatedItem struct {
	IngredientID int64  `json:"ingredientId"`
	ProductName  string `json:"productName"`
	Quantity     int    `json:"quantity"`
}
