package handler

import (
	"net/http"
	"strconv"

	"github.com/coffeeshop/stock-service/internal/service"
	"github.com/gin-gonic/gin"
)

type StockHandler struct {
	stockService service.StockService
}

// NewStockHandler is the constructor — wired in main.go
// In Java/Spring Boot: Spring injects via @Autowired / constructor injection
// In .NET:             registered in Program.cs, injected automatically
// In Go:               called manually in main.go
func NewStockHandler(stockService service.StockService) *StockHandler {
	return &StockHandler{stockService: stockService}
}

// FindAll handles GET /api/v1/stock
// Returns all stock levels — tries Redis first, falls back to PostgreSQL
func (h *StockHandler) FindAll(c *gin.Context) {
	// c *gin.Context carries the request and response
	// In Java/Spring Boot: HttpServletRequest / HttpServletResponse (hidden by Spring)
	// In .NET:             HttpContext (injected automatically)
	// In Go/Gin:           *gin.Context passed explicitly to every handler

	levels, err := h.stockService.GetAllStock(c.Request.Context())
	if err != nil {
		// c.JSON writes the status code and JSON body in one call
		// In Java/Spring Boot: ResponseEntity.status(500).body(...)
		// In .NET:             return StatusCode(500, new { error = ... })
		// In Go/Gin:           c.JSON(statusCode, body)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve stock levels",
		})
		return
	}

	if levels == nil {
		// Return empty array instead of null — cleaner for Angular to handle
		c.JSON(http.StatusOK, []interface{}{})
		return
	}

	c.JSON(http.StatusOK, levels)
}

// FindById handles GET /api/v1/stock/:id
func (h *StockHandler) FindById(c *gin.Context) {
	// Extract path parameter :id
	// In Java/Spring Boot: @PathVariable Long id
	// In .NET:             [FromRoute] long id
	// In Go/Gin:           c.Param("id") — always a string, needs parsing
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid stock level ID",
		})
		return
	}

	level, err := h.stockService.GetStockByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve stock level",
		})
		return
	}

	if level == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Stock level not found",
		})
		return
	}

	c.JSON(http.StatusOK, level)
}
