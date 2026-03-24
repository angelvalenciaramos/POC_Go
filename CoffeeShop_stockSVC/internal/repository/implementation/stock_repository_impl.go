package repoimpl

import (
	"context"
	"errors"
	"time"

	"github.com/coffeeshop/stock-service/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type stockRepositoryImpl struct {
	db *pgxpool.Pool
}

func NewStockRepository(db *pgxpool.Pool) *stockRepositoryImpl {
	return &stockRepositoryImpl{db: db}
}

func (r *stockRepositoryImpl) FindAll(ctx context.Context) ([]domain.StockLevel, error) {
	// JOIN with ingredients to get name and unit alongside stock levels
	// In Java/Spring Boot: equivalent to a @Query with JOIN FETCH
	// In .NET/EF Core:     equivalent to Include() for eager loading
	// In Go/pgx:           plain SQL JOIN — no ORM, full control
	query := `
		SELECT sl.id, sl.ingredient_id, sl.quantity, sl.min_threshold,
		       sl.last_sale_at, sl.last_restock_at, sl.updated_at,
		       i.name, i.unit
		FROM stock_levels sl
		JOIN ingredients i ON i.id = sl.ingredient_id
		WHERE i.active = true
		ORDER BY i.name
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var levels []domain.StockLevel
	for rows.Next() {
		var sl domain.StockLevel
		err := rows.Scan(
			&sl.ID, &sl.IngredientID, &sl.Quantity, &sl.MinThreshold,
			&sl.LastSaleAt, &sl.LastRestockAt, &sl.UpdatedAt,
			&sl.IngredientName, &sl.Unit,
		)
		if err != nil {
			return nil, err
		}
		levels = append(levels, sl)
	}
	return levels, nil
}

func (r *stockRepositoryImpl) FindByID(ctx context.Context, id int64) (*domain.StockLevel, error) {
	query := `
		SELECT sl.id, sl.ingredient_id, sl.quantity, sl.min_threshold,
		       sl.last_sale_at, sl.last_restock_at, sl.updated_at,
		       i.name, i.unit
		FROM stock_levels sl
		JOIN ingredients i ON i.id = sl.ingredient_id
		WHERE sl.id = $1
	`

	var sl domain.StockLevel
	err := r.db.QueryRow(ctx, query, id).Scan(
		&sl.ID, &sl.IngredientID, &sl.Quantity, &sl.MinThreshold,
		&sl.LastSaleAt, &sl.LastRestockAt, &sl.UpdatedAt,
		&sl.IngredientName, &sl.Unit,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &sl, nil
}

func (r *stockRepositoryImpl) FindByIngredientID(ctx context.Context, ingredientID int64) (*domain.StockLevel, error) {
	query := `
		SELECT sl.id, sl.ingredient_id, sl.quantity, sl.min_threshold,
		       sl.last_sale_at, sl.last_restock_at, sl.updated_at,
		       i.name, i.unit
		FROM stock_levels sl
		JOIN ingredients i ON i.id = sl.ingredient_id
		WHERE sl.ingredient_id = $1
	`

	var sl domain.StockLevel
	err := r.db.QueryRow(ctx, query, ingredientID).Scan(
		&sl.ID, &sl.IngredientID, &sl.Quantity, &sl.MinThreshold,
		&sl.LastSaleAt, &sl.LastRestockAt, &sl.UpdatedAt,
		&sl.IngredientName, &sl.Unit,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &sl, nil
}

func (r *stockRepositoryImpl) Decrement(ctx context.Context, ingredientID int64, quantity int) (*domain.StockLevel, error) {
	// Use a transaction to ensure the decrement and the timestamp update
	// are atomic — either both happen or neither does
	// In Java/Spring Boot: @Transactional handles this automatically
	// In .NET/EF Core:     DbContext.Database.BeginTransactionAsync()
	// In Go/pgx:           we manage the transaction manually
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx) // rolls back only if Commit() was not called

	query := `
		UPDATE stock_levels
		SET quantity      = quantity - $1,
		    last_sale_at  = $2,
		    updated_at    = $2
		WHERE ingredient_id = $3
		AND   quantity - $1 >= 0        -- prevent negative stock
		RETURNING id, ingredient_id, quantity, min_threshold,
		          last_sale_at, last_restock_at, updated_at
	`

	now := time.Now()
	var sl domain.StockLevel
	err = tx.QueryRow(ctx, query, quantity, now, ingredientID).Scan(
		&sl.ID, &sl.IngredientID, &sl.Quantity, &sl.MinThreshold,
		&sl.LastSaleAt, &sl.LastRestockAt, &sl.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil // means stock went negative — prevented by constraint
		}
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &sl, nil
}

func (r *stockRepositoryImpl) Increment(ctx context.Context, ingredientID int64, quantity int) (*domain.StockLevel, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	query := `
		UPDATE stock_levels
		SET quantity        = quantity + $1,
		    last_restock_at = $2,
		    updated_at      = $2
		WHERE ingredient_id = $3
		RETURNING id, ingredient_id, quantity, min_threshold,
		          last_sale_at, last_restock_at, updated_at
	`

	now := time.Now()
	var sl domain.StockLevel
	err = tx.QueryRow(ctx, query, quantity, now, ingredientID).Scan(
		&sl.ID, &sl.IngredientID, &sl.Quantity, &sl.MinThreshold,
		&sl.LastSaleAt, &sl.LastRestockAt, &sl.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &sl, nil
}
