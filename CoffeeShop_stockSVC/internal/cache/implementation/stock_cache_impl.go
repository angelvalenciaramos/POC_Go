package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/coffeeshop/stock-service/internal/domain"
	"github.com/redis/go-redis/v9"
)

// stockCacheImpl holds the Redis client
type stockCacheImpl struct {
	client *redis.Client
}

// NewStockCache is the constructor — called in main.go
func NewStockCache(client *redis.Client) *stockCacheImpl {
	return &stockCacheImpl{client: client}
}

// key builds the Redis key for a given ingredient ID
// Result: "stock:1", "stock:2", etc.
// In Java/Spring Boot: @Cacheable(key = "'stock:' + #ingredientId")
// In .NET:             $"stock:{ingredientId}"
// In Go:               fmt.Sprintf("stock:%d", ingredientID)
func (c *stockCacheImpl) key(ingredientID int64) string {
	return fmt.Sprintf("stock:%d", ingredientID)
}

// Get retrieves a single stock level from Redis
func (c *stockCacheImpl) Get(ctx context.Context, ingredientID int64) (*domain.StockLevel, error) {
	// Fetch the JSON string from Redis
	val, err := c.client.Get(ctx, c.key(ingredientID)).Result()
	if err != nil {
		// redis.Nil means the key doesn't exist — cache miss, not an error
		// In Java/Spring Boot: equivalent to cache returning null
		// In .NET:             equivalent to IDistributedCache returning null
		// In Go:               we check explicitly for redis.Nil
		if err == redis.Nil {
			return nil, nil // cache miss — caller will fall back to PostgreSQL
		}
		return nil, err // real error — connection issue, timeout, etc.
	}

	// Deserialize JSON back into a StockLevel struct
	// In Java/Spring Boot: Jackson does this automatically via RedisTemplate
	// In .NET:             JsonSerializer.Deserialize<T>()
	// In Go:               json.Unmarshal() — always manual
	var stockLevel domain.StockLevel
	if err := json.Unmarshal([]byte(val), &stockLevel); err != nil { // deserialize JSON string into struct
		return nil, fmt.Errorf("failed to deserialize stock level from cache: %w", err)
	}

	return &stockLevel, nil
}

// Set stores a single stock level in Redis
func (c *stockCacheImpl) Set(ctx context.Context, stockLevel *domain.StockLevel) error {
	// Serialize the struct to JSON
	// In Java/Spring Boot: Jackson does this automatically
	// In .NET:             JsonSerializer.Serialize()
	// In Go:               json.Marshal() — always manual
	data, err := json.Marshal(stockLevel) // serialize struct to JSON string
	if err != nil {
		return fmt.Errorf("failed to serialize stock level for cache: %w", err)
	}

	// Store in Redis with no TTL (0 = never expires)
	// Stock levels are invalidated by AMQP events, not by time
	// If we used TTL, stale data could show in the UI between events
	return c.client.Set(ctx, c.key(stockLevel.IngredientID), data, 0).Err()
}

// Delete removes a stock level from Redis
func (c *stockCacheImpl) Delete(ctx context.Context, ingredientID int64) error {
	return c.client.Del(ctx, c.key(ingredientID)).Err()
}

// GetAll retrieves all stock levels from Redis using key pattern stock:*
func (c *stockCacheImpl) GetAll(ctx context.Context) ([]domain.StockLevel, error) {
	// KEYS stock:* finds all keys matching the pattern
	// In production with millions of keys you'd use SCAN instead of KEYS
	// KEYS blocks Redis while scanning — SCAN does it incrementally
	// For a coffee shop, KEYS is fine
	keys, err := c.client.Keys(ctx, "stock:*").Result()
	if err != nil {
		return nil, err
	}

	// No keys found — cache is empty (cold start or first run)
	if len(keys) == 0 {
		return nil, nil
	}

	// MGET fetches multiple keys in a single Redis round trip
	// Much more efficient than calling GET N times in a loop
	// In Java/Spring Boot: redisTemplate.opsForValue().multiGet(keys)
	// In .NET:             IDatabase.StringGetAsync(keys)
	// In Go:               client.MGet(ctx, keys...)
	values, err := c.client.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, err
	}

	var stockLevels []domain.StockLevel
	for _, val := range values {
		if val == nil {
			continue // key expired between KEYS and MGET — skip it
		}

		var sl domain.StockLevel
		if err := json.Unmarshal([]byte(val.(string)), &sl); err != nil {
			return nil, fmt.Errorf("failed to deserialize stock level: %w", err)
		}
		stockLevels = append(stockLevels, sl)
	}

	return stockLevels, nil
}

// SetAll stores all stock levels in Redis using a pipeline
// A pipeline batches multiple commands into one round trip
// Called on startup to warm up the cache from PostgreSQL
func (c *stockCacheImpl) SetAll(ctx context.Context, stockLevels []domain.StockLevel) error {
	if len(stockLevels) == 0 {
		return nil
	}

	// Pipeline sends all SET commands at once instead of one by one
	// In Java/Spring Boot: redisTemplate.executePipelined()
	// In .NET:             IDatabase.CreateBatch()
	// In Go:               client.Pipeline()
	pipe := c.client.Pipeline()

	for _, sl := range stockLevels {
		data, err := json.Marshal(sl)
		if err != nil {
			return fmt.Errorf("failed to serialize stock level %d: %w", sl.IngredientID, err)
		}
		pipe.Set(ctx, c.key(sl.IngredientID), data, 0)
	}

	// Execute all commands in one round trip
	_, err := pipe.Exec(ctx)
	return err
}

// =============================================================================
// helper — extracts ingredientID from a Redis key like "stock:42"
// Used internally when parsing GetAll results
// =============================================================================
func extractIngredientID(key string) string {
	parts := strings.Split(key, ":")
	if len(parts) != 2 {
		return ""
	}
	return parts[1]
}
