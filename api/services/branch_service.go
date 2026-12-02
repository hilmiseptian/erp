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
	ErrBranchNotFound = errors.New("branch not found")
	ErrBranchInvalid  = errors.New("invalid branch")
)

type BranchService struct {
	Repo *repositories.BranchRepository
}

func NewBranchService(repo *repositories.BranchRepository) *BranchService {
	return &BranchService{Repo: repo}
}

func (s *BranchService) List(companyID uint64, search, status string, limit, offset int) ([]models.BranchRecord, int, error) {
	return s.Repo.List(companyID, strings.TrimSpace(search), status, limit, offset)
}

func (s *BranchService) Get(companyID, id uint64) (*models.BranchRecord, error) {
	branch, err := s.Repo.Get(companyID, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrBranchNotFound
	}
	return branch, err
}

func (s *BranchService) Save(companyID, id uint64, branch models.BranchRecord) (uint64, error) {
	branch.Name = strings.TrimSpace(branch.Name)
	branch.City = cleanBranchField(branch.City)
	branch.Address = cleanBranchField(branch.Address)
	if companyID == 0 || branch.Name == "" || len(branch.Name) > 255 || branch.City != nil && len(*branch.City) > 255 || branch.Address != nil && len(*branch.Address) > 255 {
		return 0, fmt.Errorf("%w: branch name is required; city and address must not exceed 255 characters", ErrBranchInvalid)
	}
	if id > 0 {
		if _, err := s.Get(companyID, id); err != nil {
			return 0, err
		}
	}
	return s.Repo.Save(companyID, id, branch)
}

func (s *BranchService) SetActive(companyID, id uint64, active bool) error {
	if _, err := s.Get(companyID, id); err != nil {
		return err
	}
	return s.Repo.SetActive(companyID, id, active)
}

func cleanBranchField(value *string) *string {
	if value == nil {
		return nil
	}
	cleaned := strings.TrimSpace(*value)
	if cleaned == "" {
		return nil
	}
	return &cleaned
}
