package models

import "time"

// BranchRecord is a company-owned branch record shared with POS.
type BranchRecord struct {
	ID        uint64     `json:"id"`
	CompanyID uint64     `json:"company_id"`
	Name      string     `json:"name"`
	City      *string    `json:"city"`
	Code      string     `json:"code"`
	Address   *string    `json:"address"`
	IsActive  bool       `json:"is_active"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}
