package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"erp-api/middleware"
	"erp-api/models"
	"erp-api/services"
	"github.com/gin-gonic/gin"
)

type CategoryHandler struct{ Service *services.CategoryService }

func NewCategoryHandler(service *services.CategoryService) *CategoryHandler {
	return &CategoryHandler{Service: service}
}

type categoryPayload struct {
	Name      string   `json:"name"`
	SortOrder int      `json:"sort_order"`
	IsActive  *bool    `json:"is_active"`
	BranchIDs []uint64 `json:"branch_ids"`
}
type subCategoryPayload struct {
	CategoryID uint64 `json:"category_id"`
	Name       string `json:"name"`
	IsActive   *bool  `json:"is_active"`
}

func categoryCompany(c *gin.Context) uint64 {
	v, _ := c.Get("authUser")
	u, ok := v.(middleware.AuthUser)
	if !ok {
		return 0
	}
	return u.CompanyID
}

func (h *CategoryHandler) Branches(c *gin.Context) {
	data, err := h.Service.Branches(categoryCompany(c))
	if err != nil {
		masterInternal(c, err)
		return
	}
	c.JSON(200, gin.H{"data": data})
}
func (h *CategoryHandler) Categories(c *gin.Context) {
	data, err := h.Service.Categories(categoryCompany(c), c.Query("status"))
	if err != nil {
		masterInternal(c, err)
		return
	}
	c.JSON(200, gin.H{"data": data})
}
func (h *CategoryHandler) SaveCategory(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	var p categoryPayload
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(400, gin.H{"message": "Invalid request body"})
		return
	}
	active := true
	if p.IsActive != nil {
		active = *p.IsActive
	}
	item := models.Category{Name: p.Name, SortOrder: p.SortOrder, IsActive: active}
	if err := h.Service.SaveCategory(categoryCompany(c), id, item, p.BranchIDs); err != nil {
		masterError(c, err)
		return
	}
	status := 200
	if id == 0 {
		status = 201
	}
	c.JSON(status, gin.H{"message": "Category saved successfully"})
}
func (h *CategoryHandler) SetCategoryActive(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	var p struct {
		IsActive *bool `json:"is_active"`
	}
	if err := c.ShouldBindJSON(&p); err != nil || p.IsActive == nil {
		c.JSON(400, gin.H{"message": "is_active is required"})
		return
	}
	if err := h.Service.SetCategoryActive(categoryCompany(c), id, *p.IsActive); err != nil {
		masterError(c, err)
		return
	}
	c.JSON(200, gin.H{"message": "Category status updated successfully"})
}
func (h *CategoryHandler) SubCategories(c *gin.Context) {
	categoryID, _ := strconv.ParseUint(c.Query("category_id"), 10, 64)
	data, err := h.Service.SubCategories(categoryCompany(c), categoryID, c.Query("status"))
	if err != nil {
		masterInternal(c, err)
		return
	}
	c.JSON(200, gin.H{"data": data})
}
func (h *CategoryHandler) SaveSubCategory(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	var p subCategoryPayload
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(400, gin.H{"message": "Invalid request body"})
		return
	}
	active := true
	if p.IsActive != nil {
		active = *p.IsActive
	}
	item := models.SubCategory{CategoryID: p.CategoryID, Name: p.Name, IsActive: active}
	if err := h.Service.SaveSubCategory(categoryCompany(c), id, item); err != nil {
		masterError(c, err)
		return
	}
	status := 200
	if id == 0 {
		status = 201
	}
	c.JSON(status, gin.H{"message": "Subcategory saved successfully"})
}
func (h *CategoryHandler) SetSubCategoryActive(c *gin.Context) {
	id, ok := masterID(c)
	if !ok {
		return
	}
	var p struct {
		IsActive *bool `json:"is_active"`
	}
	if err := c.ShouldBindJSON(&p); err != nil || p.IsActive == nil {
		c.JSON(400, gin.H{"message": "is_active is required"})
		return
	}
	if err := h.Service.SetSubCategoryActive(categoryCompany(c), id, *p.IsActive); err != nil {
		masterError(c, err)
		return
	}
	c.JSON(200, gin.H{"message": "Subcategory status updated successfully"})
}
func masterID(c *gin.Context) (uint64, bool) {
	raw := c.Param("id")
	if raw == "" {
		return 0, true
	}
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || id == 0 {
		c.JSON(400, gin.H{"message": "Invalid ID"})
		return 0, false
	}
	return id, true
}
func masterError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrMasterNotFound):
		c.JSON(404, gin.H{"message": err.Error()})
	case errors.Is(err, services.ErrMasterInvalid):
		c.JSON(422, gin.H{"message": err.Error()})
	default:
		masterInternal(c, err)
	}
}
func masterInternal(c *gin.Context, err error) {
	_ = c.Error(err)
	c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
}
