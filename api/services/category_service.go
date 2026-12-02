package services

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"erp-api/models"
	"erp-api/repositories"
)

var (
	ErrMasterNotFound = errors.New("master record not found")
	ErrMasterInvalid  = errors.New("invalid master data")
)

type CategoryService struct {
	Repo *repositories.CategoryRepository
}

func NewCategoryService(repo *repositories.CategoryRepository) *CategoryService {
	return &CategoryService{Repo: repo}
}
func (s *CategoryService) Branches(companyID uint64) ([]models.Branch, error) {
	return s.Repo.Branches(companyID)
}
func (s *CategoryService) Categories(companyID uint64, status string) ([]models.Category, error) {
	return s.Repo.List(companyID, status)
}
func (s *CategoryService) SubCategories(companyID, categoryID uint64, status string) ([]models.SubCategory, error) {
	return s.Repo.SubCategoryList(companyID, categoryID, status)
}
func (s *CategoryService) SaveCategory(companyID, id uint64, item models.Category, branchIDs []uint64) error {
	item.Name = strings.TrimSpace(item.Name)
	if companyID == 0 || item.Name == "" || len(item.Name) > 255 || item.SortOrder < 0 || len(branchIDs) == 0 {
		return fmt.Errorf("%w: name, sort order, and at least one branch are required", ErrMasterInvalid)
	}
	seen := make(map[uint64]bool, len(branchIDs))
	uniqueBranchIDs := make([]uint64, 0, len(branchIDs))
	for _, branchID := range branchIDs {
		if seen[branchID] {
			continue
		}
		seen[branchID] = true
		uniqueBranchIDs = append(uniqueBranchIDs, branchID)
		valid, err := s.Repo.BranchAvailable(companyID, branchID)
		if err != nil {
			return err
		}
		if !valid {
			return fmt.Errorf("%w: select branches from the current company", ErrMasterInvalid)
		}
	}
	branchIDs = uniqueBranchIDs
	if id == 0 {
		item.IsActive = true
	} else if _, err := s.Repo.Get(companyID, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrMasterNotFound
		}
		return err
	}
	return s.Repo.Save(companyID, id, item, branchIDs)
}
func (s *CategoryService) SetCategoryActive(companyID, id uint64, active bool) error {
	if _, err := s.Repo.Get(companyID, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrMasterNotFound
		}
		return err
	}
	return s.Repo.SetActive(companyID, id, active)
}
func (s *CategoryService) SaveSubCategory(companyID, id uint64, item models.SubCategory) error {
	item.Name = strings.TrimSpace(item.Name)
	if companyID == 0 || item.CategoryID == 0 || item.Name == "" || len(item.Name) > 255 {
		return fmt.Errorf("%w: category and name are required", ErrMasterInvalid)
	}
	valid, err := s.Repo.CategoryAvailable(companyID, item.CategoryID)
	if err != nil {
		return err
	}
	if !valid {
		return fmt.Errorf("%w: category is unavailable", ErrMasterInvalid)
	}
	if id > 0 {
		current, err := s.Repo.GetSubCategory(companyID, id)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrMasterNotFound
			}
			return err
		}
		if current.CategoryID != item.CategoryID {
			inUse, err := s.Repo.SubCategoryHasItems(companyID, id)
			if err != nil {
				return err
			}
			if inUse {
				return fmt.Errorf("%w: a subcategory assigned to items cannot be moved to another category", ErrMasterInvalid)
			}
		}
	}
	item.CompanyID = companyID
	return s.Repo.SaveSubCategory(companyID, id, item)
}
func (s *CategoryService) SetSubCategoryActive(companyID, id uint64, active bool) error {
	if _, err := s.Repo.GetSubCategory(companyID, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrMasterNotFound
		}
		return err
	}
	return s.Repo.SetSubCategoryActive(companyID, id, active)
}
