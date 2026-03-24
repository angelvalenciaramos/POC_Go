package repository

import (
	"context"

	"github.com/coffeeshop/stock-service/internal/domain"
)

type IngredientRepository interface {
	FindAll(ctx context.Context) ([]domain.Ingredient, error)
	FindByID(ctx context.Context, id int64) (*domain.Ingredient, error)
	Save(ctx context.Context, ingredient *domain.Ingredient) (*domain.Ingredient, error)
	Update(ctx context.Context, ingredient *domain.Ingredient) (*domain.Ingredient, error)
}
