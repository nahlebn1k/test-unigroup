package http

import (
	"net/http"
	"strconv"
	"test-unigroup-products/internal/application"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	service application.Service
}

func NewHandler(service application.Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) CreateProduct(c *gin.Context) {
	var req CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": errInvalidRequestBody})
		return
	}

	product, err := h.service.CreateProduct(c.Request.Context(), req.Name, req.Price)
	if err != nil {
		handleError(c, err)
		return
	}

	resp := toProductResponseDTO(product)
	c.JSON(http.StatusCreated, resp)
}

func (h *Handler) GetProductList(c *gin.Context) {
	lastIdStr := c.Query("last_id")
	limitStr := c.Query("limit")

	lastID := uuid.Nil
	if lastIdStr != "" {
		var err error
		lastID, err = uuid.Parse(lastIdStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": errInvalidLastID})
			return
		}
	}

	if limitStr == "" {
		limitStr = "20"
	}
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 || limit > 100 {
		c.JSON(http.StatusBadRequest, gin.H{"error": errInvalidLimit})
		return
	}

	products, err := h.service.GetProductList(c.Request.Context(), lastID, limit)
	if err != nil {
		handleError(c, err)
		return
	}

	ps := make([]ProductResponse, len(products))
	for i := range products {
		ps[i] = *toProductResponseDTO(&products[i])
	}

	resp := &ListProductsResponse{
		Products: ps,
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) DeleteProduct(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": errInvalidID})
		return
	}
	err = h.service.DeleteProduct(c.Request.Context(), id)
	if err != nil {
		handleError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}
