package http

import (
	"net/http"

	"github.com/OrazKhairulla/playbook-crud/internal/model"
	"github.com/OrazKhairulla/playbook-crud/internal/usecase"
	"github.com/gin-gonic/gin"
)

type PlaybookHandler struct {
	uc usecase.PlaybookUsecase
}

func NewPlaybookHandler(uc usecase.PlaybookUsecase) *PlaybookHandler {
	return &PlaybookHandler{uc: uc}
}

// Create - POST /api/playbook
func (h *PlaybookHandler) Create(c *gin.Context) {
	var req model.Playbook
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// set default status if empty
	if req.Status == "" {
		req.Status = model.StatusDraft
	}
	created, err := h.uc.Create(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, created)
}

// GetAll - GET /api/playbook
func (h *PlaybookHandler) GetAll(c *gin.Context) {
	list, err := h.uc.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, list)
}

// GetByID - GET /api/playbook/:id
func (h *PlaybookHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	pb, err := h.uc.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, pb)
}

// Update - PUT /api/playbook/:id
func (h *PlaybookHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var req model.Playbook
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	req.ID = id
	updated, err := h.uc.Update(&req)
	if err != nil {
		if err == model.ErrNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, updated)
}

// Delete - DELETE /api/playbook/:id
func (h *PlaybookHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.uc.Delete(id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}
