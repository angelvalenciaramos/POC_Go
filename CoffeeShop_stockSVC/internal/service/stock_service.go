package service

import (
	"context"

	"github.com/coffeeshop/stock-service/internal/domain"
	"github.com/coffeeshop/stock-service/internal/messaging/events"
)

type StockService interface {
	// HTTP handlers call these
	GetAllStock(ctx context.Context) ([]domain.StockLevel, error)
	GetStockByID(ctx context.Context, id int64) (*domain.StockLevel, error)

	GetAllIngredients(ctx context.Context) ([]domain.Ingredient, error)
	GetIngredientByID(ctx context.Context, id int64) (*domain.Ingredient, error)
	CreateIngredient(ctx context.Context, ingredient *domain.Ingredient) (*domain.Ingredient, error)
	UpdateIngredient(ctx context.Context, ingredient *domain.Ingredient) (*domain.Ingredient, error)

	// AMQP consumers call these
	HandleSaleCreated(ctx context.Context, event events.SaleCreatedEvent) error
	HandleRestockCreated(ctx context.Context, event events.RestockCreatedEvent) error
}
