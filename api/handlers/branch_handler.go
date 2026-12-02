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

type BranchHandler struct{ Service *services.BranchService }

func NewBranchHandler(service *services.BranchService) *BranchHandler {
	return &BranchHandler{Service: service}
}

type branchPayload struct {
	Name    string  `json:"name"`
	City    *string `json:"city"`
	Address *string `json:"address"`
}

func branchCompany(c *gin.Context) uint64 {
	value, _ := c.Get("authUser")
	user, ok := value.(middleware.AuthUser)
	if !ok {
		return 0
	}
	return user.CompanyID
}

func (h *BranchHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	branches, total, err := h.Service.List(branchCompany(c), c.Query("search"), c.Query("status"), limit, (page-1)*limit)
	if err != nil {
		branchInternal(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": branches, "pagination": gin.H{"page": page, "limit": limit, "total": total, "total_pages": (total + limit - 1) / limit}})
}

func (h *BranchHandler) Create(c *gin.Context) {
	var payload branchPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid request body"})
		return
	}
	id, err := h.Service.Save(branchCompany(c), 0, branchModel(payload))
	if err != nil {
		branchError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Branch created successfully", "data": gin.H{"id": id}})
}

func (h *BranchHandler) Update(c *gin.Context) {
	id, ok := branchID(c)
	if !ok {
		return
	}
	var payload branchPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid request body"})
		return
	}
	if _, err := h.Service.Save(branchCompany(c), id, branchModel(payload)); err != nil {
		branchError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Branch updated successfully"})
}

func (h *BranchHandler) SetActive(c *gin.Context) {
	id, ok := branchID(c)
	if !ok {
		return
	}
	var payload struct {
		IsActive *bool `json:"is_active"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil || payload.IsActive == nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "is_active is required"})
		return
	}
	if err := h.Service.SetActive(branchCompany(c), id, *payload.IsActive); err != nil {
		branchError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Branch status updated successfully"})
}

func branchModel(payload branchPayload) models.BranchRecord {
	return models.BranchRecord{Name: payload.Name, City: payload.City, Address: payload.Address}
}

func branchID(c *gin.Context) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid branch ID"})
		return 0, false
	}
	return id, true
}

func branchError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrBranchNotFound):
		c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
	case errors.Is(err, services.ErrBranchInvalid):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"message": err.Error()})
	default:
		branchInternal(c, err)
	}
}

func branchInternal(c *gin.Context, err error) {
	_ = c.Error(err)
	c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
}
