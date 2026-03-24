package handler

import (
	"net/http"
	"strconv"

	"github.com/coffeeshop/stock-service/internal/domain"
	"github.com/coffeeshop/stock-service/internal/service"
	"github.com/gin-gonic/gin"
)

type IngredientHandler struct {
	stockService service.StockService
}

func NewIngredientHandler(stockService service.StockService) *IngredientHandler {
	return &IngredientHandler{stockService: stockService}
}

// FindAll handles GET /api/v1/ingredients
func (h *IngredientHandler) FindAll(c *gin.Context) {
	ingredients, err := h.stockService.GetAllIngredients(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve ingredients",
		})
		return
	}

	if ingredients == nil {
		c.JSON(http.StatusOK, []interface{}{})
		return
	}

	c.JSON(http.StatusOK, ingredients)
}

// FindById handles GET /api/v1/ingredients/:id
func (h *IngredientHandler) FindById(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid ingredient ID",
		})
		return
	}

	ingredient, err := h.stockService.GetIngredientByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve ingredient",
		})
		return
	}

	if ingredient == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Ingredient not found",
		})
		return
	}

	c.JSON(http.StatusOK, ingredient)
}

// Create handles POST /api/v1/ingredients
func (h *IngredientHandler) Create(c *gin.Context) {
	// Bind JSON body to struct
	// In Java/Spring Boot: @RequestBody + @Valid
	// In .NET:             [FromBody] with model validation
	// In Go/Gin:           c.ShouldBindJSON() — returns error if invalid JSON
	var ingredient domain.Ingredient
	if err := c.ShouldBindJSON(&ingredient); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body: " + err.Error(),
		})
		return
	}

	saved, err := h.stockService.CreateIngredient(c.Request.Context(), &ingredient)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create ingredient",
		})
		return
	}

	// 201 Created with the saved ingredient in the body
	c.JSON(http.StatusCreated, saved)
}

// Update handles PUT /api/v1/ingredients/:id
func (h *IngredientHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid ingredient ID",
		})
		return
	}

	var ingredient domain.Ingredient
	if err := c.ShouldBindJSON(&ingredient); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body: " + err.Error(),
		})
		return
	}

	// Make sure the ID from the path is used — not whatever is in the body
	// Prevents clients from changing the ID via the request body
	ingredient.ID = id

	updated, err := h.stockService.UpdateIngredient(c.Request.Context(), &ingredient)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update ingredient",
		})
		return
	}

	if updated == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Ingredient not found",
		})
		return
	}

	c.JSON(http.StatusOK, updated)
}
