package repoimpl

import (
	"context"
	"errors"
	"time"

	"github.com/coffeeshop/stock-service/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ingredientRepositoryImpl holds the DB connection pool
// The unexported name (lowercase) means it can't be used directly outside
// this package — only through the IngredientRepository interface
type ingredientRepositoryImpl struct {
	db *pgxpool.Pool
}

func NewIngredientRepository(db *pgxpool.Pool) *ingredientRepositoryImpl {
	return &ingredientRepositoryImpl{db: db}
}

func (r *ingredientRepositoryImpl) FindAll(ctx context.Context) ([]domain.Ingredient, error) {
	query := `
		SELECT id, name, unit, category, active, created_at, updated_at
		FROM ingredients
		WHERE active = true
		ORDER BY name
	`

	// pgx.CollectRows is the modern pgx v5 way to scan multiple rows
	// In Java: equivalent to jdbcTemplate.query() or JPA findAll()
	// In .NET: equivalent to DbContext.Set<T>().ToListAsync()
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ingredients []domain.Ingredient
	for rows.Next() {
		var i domain.Ingredient
		err := rows.Scan(
			&i.ID, &i.Name, &i.Unit, &i.Category,
			&i.Active, &i.CreatedAt, &i.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		ingredients = append(ingredients, i)
	}
	return ingredients, nil
}

func (r *ingredientRepositoryImpl) FindByID(ctx context.Context, id int64) (*domain.Ingredient, error) {
	query := `
		SELECT id, name, unit, category, active, created_at, updated_at
		FROM ingredients
		WHERE id = $1
	`
	// $1 is pgx's placeholder syntax
	// In Java/Spring Boot: uses ? or :param
	// In .NET/EF Core:     uses @param or LINQ
	// In Go/pgx:           uses $1, $2, $3...

	var i domain.Ingredient
	err := r.db.QueryRow(ctx, query, id).Scan(
		&i.ID, &i.Name, &i.Unit, &i.Category,
		&i.Active, &i.CreatedAt, &i.UpdatedAt,
	)
	if err != nil {
		// pgx.ErrNoRows is like JPA's EmptyResultDataAccessException
		// or EF Core's FirstOrDefaultAsync returning null
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil // return nil to signal "not found"
		}
		return nil, err
	}
	return &i, nil
}

func (r *ingredientRepositoryImpl) Save(ctx context.Context, ingredient *domain.Ingredient) (*domain.Ingredient, error) {
	query := `
		INSERT INTO ingredients (name, unit, category, active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, name, unit, category, active, created_at, updated_at
	`
	// RETURNING lets us get the generated id and timestamps back in one query
	// In Java/Spring Boot: uses @GeneratedValue, entity is updated after save()
	// In .NET/EF Core:     entity is updated after SaveChangesAsync()
	// In Go/pgx:           we use RETURNING explicitly

	now := time.Now()
	ingredient.CreatedAt = now
	ingredient.UpdatedAt = now
	ingredient.Active = true

	var saved domain.Ingredient
	err := r.db.QueryRow(ctx, query,
		ingredient.Name,
		ingredient.Unit,
		ingredient.Category,
		ingredient.Active,
		ingredient.CreatedAt,
		ingredient.UpdatedAt,
	).Scan(
		&saved.ID, &saved.Name, &saved.Unit, &saved.Category,
		&saved.Active, &saved.CreatedAt, &saved.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &saved, nil
}

func (r *ingredientRepositoryImpl) Update(ctx context.Context, ingredient *domain.Ingredient) (*domain.Ingredient, error) {
	query := `
		UPDATE ingredients
		SET name = $1, unit = $2, category = $3, active = $4, updated_at = $5
		WHERE id = $6
		RETURNING id, name, unit, category, active, created_at, updated_at
	`

	ingredient.UpdatedAt = time.Now()

	var updated domain.Ingredient
	err := r.db.QueryRow(ctx, query,
		ingredient.Name,
		ingredient.Unit,
		ingredient.Category,
		ingredient.Active,
		ingredient.UpdatedAt,
		ingredient.ID,
	).Scan( // SCAN maps to the RETURNING columns from the struct fields
		&updated.ID, &updated.Name, &updated.Unit, &updated.Category,
		&updated.Active, &updated.CreatedAt, &updated.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &updated, nil
}
