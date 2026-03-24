package repository

import (
	"context"
	"github.com/coffeeshop/stock-service/internal/domain"
)

type StockRepository interface {
	FindAll(ctx context.Context) ([]domain.StockLevel, error)
	FindByID(ctx context.Context, id int64) (*domain.StockLevel, error)
	FindByIngredientID(ctx context.Context, ingredientID int64) (*domain.StockLevel, error)
	Decrement(ctx context.Context, ingredientID int64, quantity int) (*domain.StockLevel, error)
	Increment(ctx context.Context, ingredientID int64, quantity int) (*domain.StockLevel, error)
}