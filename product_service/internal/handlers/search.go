package handlers

import (
	"net/http"

	"product_service/internal/elasticsearch"

	"github.com/gin-gonic/gin"
)

type SearchHandler struct {
	ElasticSearch *elasticsearch.Client
}

func NewSearchHandler(es *elasticsearch.Client) *SearchHandler {
	return &SearchHandler{ElasticSearch: es}
}

func (h *SearchHandler) SearchProducts(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "search query is required"})
		return
	}

	results, err := h.ElasticSearch.Search(c.Request.Context(), "products", query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"results": results,
		"count":   len(results),
	})
}

func (h *SearchHandler) SearchOrders(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "search query is required"})
		return
	}

	// Add user_id filter to search
	searchQuery := "user_id:" + string(rune(userID.(int64))) + " AND " + query
	results, err := h.ElasticSearch.Search(c.Request.Context(), "orders", searchQuery)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"results": results,
		"count":   len(results),
	})
}
