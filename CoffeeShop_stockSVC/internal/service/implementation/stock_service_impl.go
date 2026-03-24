package service

import (
	"context"
	"fmt"
	"log"

	"github.com/coffeeshop/stock-service/internal/cache"
	"github.com/coffeeshop/stock-service/internal/domain"
	"github.com/coffeeshop/stock-service/internal/messaging/events"
	"github.com/coffeeshop/stock-service/internal/messaging/publisher"
	"github.com/coffeeshop/stock-service/internal/repository"
)

type stockServiceImpl struct {
	stockRepo      repository.StockRepository
	ingredientRepo repository.IngredientRepository
	stockCache     cache.StockCache
	publisher      publisher.EventPublisher
}

// NewStockService is the constructor — wired manually in main.go
// In Java/Spring Boot: Spring creates this via @Service + constructor injection
// In .NET:             registered in Program.cs via builder.Services.AddScoped
// In Go:               you call this yourself in main.go
func NewStockService(
	stockRepo repository.StockRepository,
	ingredientRepo repository.IngredientRepository,
	stockCache cache.StockCache,
	publisher publisher.EventPublisher,
) *stockServiceImpl {
	return &stockServiceImpl{
		stockRepo:      stockRepo,
		ingredientRepo: ingredientRepo,
		stockCache:     stockCache,
		publisher:      publisher,
	}
}

// =============================================================================
// HTTP-facing methods
// =============================================================================

// GetAllStock returns all stock levels
// Cache-first: tries Redis first, falls back to PostgreSQL on miss
func (s *stockServiceImpl) GetAllStock(ctx context.Context) ([]domain.StockLevel, error) {
	// Try cache first
	cached, err := s.stockCache.GetAll(ctx)
	if err != nil {
		// Cache error is not fatal — log and fall back to DB
		// In Java/Spring Boot: same pattern with @Cacheable fallback
		// In .NET:             same pattern with IDistributedCache fallback
		log.Printf("Cache GetAll error, falling back to DB: %v", err)
	}

	if cached != nil {
		log.Println("Cache HIT — GetAllStock")
		return cached, nil
	}

	// Cache miss — load from PostgreSQL
	log.Println("Cache MISS — GetAllStock, loading from DB")
	levels, err := s.stockRepo.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get stock levels: %w", err)
	}

	// Warm up cache for next request
	if err := s.stockCache.SetAll(ctx, levels); err != nil {
		log.Printf("Failed to warm cache: %v", err) // non-fatal
	}

	return levels, nil
}

// GetStockByID returns a single stock level by ID
func (s *stockServiceImpl) GetStockByID(ctx context.Context, id int64) (*domain.StockLevel, error) {
	level, err := s.stockRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get stock level %d: %w", id, err)
	}
	return level, nil
}

// GetAllIngredients returns all active ingredients
func (s *stockServiceImpl) GetAllIngredients(ctx context.Context) ([]domain.Ingredient, error) {
	ingredients, err := s.ingredientRepo.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get ingredients: %w", err)
	}
	return ingredients, nil
}

// GetIngredientByID returns a single ingredient by ID
func (s *stockServiceImpl) GetIngredientByID(ctx context.Context, id int64) (*domain.Ingredient, error) {
	ingredient, err := s.ingredientRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get ingredient %d: %w", id, err)
	}
	return ingredient, nil
}

// CreateIngredient saves a new ingredient and initializes its stock level
func (s *stockServiceImpl) CreateIngredient(ctx context.Context, ingredient *domain.Ingredient) (*domain.Ingredient, error) {
	saved, err := s.ingredientRepo.Save(ctx, ingredient)
	if err != nil {
		return nil, fmt.Errorf("failed to create ingredient: %w", err)
	}
	return saved, nil
}

// UpdateIngredient updates an existing ingredient
func (s *stockServiceImpl) UpdateIngredient(ctx context.Context, ingredient *domain.Ingredient) (*domain.Ingredient, error) {
	updated, err := s.ingredientRepo.Update(ctx, ingredient)
	if err != nil {
		return nil, fmt.Errorf("failed to update ingredient: %w", err)
	}
	if updated == nil {
		return nil, nil // not found
	}
	return updated, nil
}

// =============================================================================
// AMQP-facing methods — called by consumers
// =============================================================================

// HandleSaleCreated processes a sale.created event from Purchases Service
// Flow:
// 1. For each item in the sale, decrement stock in PostgreSQL
// 2. Update Redis cache
// 3. Check if stock dropped below threshold
// 4. If low → publish stock.low event back to Purchases Service
func (s *stockServiceImpl) HandleSaleCreated(ctx context.Context, event events.SaleCreatedEvent) error {
	log.Printf("Handling sale.created saleId=%d, items=%d", event.SaleID, len(event.Items))

	for _, item := range event.Items {
		// Decrement stock in PostgreSQL
		updated, err := s.stockRepo.Decrement(ctx, item.IngredientID, item.Quantity)
		if err != nil {
			return fmt.Errorf("failed to decrement stock for ingredientId=%d: %w", item.IngredientID, err)
		}

		if updated == nil {
			// Quantity would go negative — constraint prevented it
			log.Printf("WARNING: insufficient stock for ingredientId=%d, quantity=%d",
				item.IngredientID, item.Quantity)
			continue
		}

		// Update Redis cache with new quantity
		if err := s.stockCache.Set(ctx, updated); err != nil {
			// Non-fatal — cache will be inconsistent but DB is correct
			log.Printf("Failed to update cache for ingredientId=%d: %v", item.IngredientID, err)
		}

		// Check if stock dropped below threshold
		// IsLow() is the domain method we defined on StockLevel
		if updated.IsLow() {
			log.Printf("Stock LOW for ingredientId=%d, quantity=%d, threshold=%d",
				item.IngredientID, updated.Quantity, updated.MinThreshold)

			// Publish stock.low event — Purchases Service will create a suggestion
			stockLowEvent := events.StockLowEvent{
				IngredientID:   updated.IngredientID,
				IngredientName: updated.IngredientName,
				CurrentLevel:   updated.Quantity,
				MinThreshold:   updated.MinThreshold,
			}

			if err := s.publisher.PublishStockLow(ctx, stockLowEvent); err != nil {
				// Log but don't fail — stock was decremented successfully
				// The suggestion creation can be retried or done manually
				log.Printf("Failed to publish stock.low for ingredientId=%d: %v",
					item.IngredientID, err)
			}
		}
	}

	return nil
}

// HandleRestockCreated processes a restock.created event from Purchases Service
// Flow:
// 1. Increment stock in PostgreSQL
// 2. Update Redis cache
func (s *stockServiceImpl) HandleRestockCreated(ctx context.Context, event events.RestockCreatedEvent) error {
	log.Printf("Handling restock.created restockId=%d, ingredientId=%d, quantity=%d",
		event.RestockID, event.IngredientID, event.Quantity)

	// Increment stock in PostgreSQL
	updated, err := s.stockRepo.Increment(ctx, event.IngredientID, event.Quantity)
	if err != nil {
		return fmt.Errorf("failed to increment stock for ingredientId=%d: %w", event.IngredientID, err)
	}

	if updated == nil {
		return fmt.Errorf("stock level not found for ingredientId=%d", event.IngredientID)
	}

	// Update Redis cache with new quantity
	if err := s.stockCache.Set(ctx, updated); err != nil {
		log.Printf("Failed to update cache for ingredientId=%d: %v", event.IngredientID, err)
	}

	log.Printf("Stock incremented for ingredientId=%d, new quantity=%d",
		event.IngredientID, updated.Quantity)

	return nil
}
