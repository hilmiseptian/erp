package models

import "time"

type Category struct {
	ID        uint64    `json:"id"`
	CompanyID uint64    `json:"company_id"`
	Name      string    `json:"name"`
	Code      string    `json:"code"`
	IsActive  bool      `json:"is_active"`
	SortOrder int       `json:"sort_order"`
	Branches  []Branch  `json:"branches"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type SubCategory struct {
	ID           uint64    `json:"id"`
	CompanyID    uint64    `json:"company_id"`
	CategoryID   uint64    `json:"category_id"`
	CategoryName string    `json:"category_name"`
	Name         string    `json:"name"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
