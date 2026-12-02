package repositories

import (
	"database/sql"
	"strconv"
	"strings"
	"unicode"

	"erp-api/models"
)

type BranchRepository struct{ DB *sql.DB }

func NewBranchRepository(db *sql.DB) *BranchRepository {
	return &BranchRepository{DB: db}
}

func (r *BranchRepository) List(companyID uint64, search, status string, limit, offset int) ([]models.BranchRecord, int, error) {
	where := []string{"company_id=?"}
	args := []any{companyID}
	if search != "" {
		where = append(where, "(name LIKE ? OR code LIKE ? OR city LIKE ? OR address LIKE ?)")
		like := "%" + search + "%"
		args = append(args, like, like, like, like)
	}
	if status == "active" || status == "inactive" {
		where = append(where, "is_active=?")
		args = append(args, status == "active")
	}
	clause := strings.Join(where, " AND ")
	var total int
	if err := r.DB.QueryRow(`SELECT COUNT(*) FROM branches WHERE `+clause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	queryArgs := append(append([]any{}, args...), limit, offset)
	rows, err := r.DB.Query(`SELECT id,company_id,name,city,code,address,is_active,created_at,updated_at FROM branches WHERE `+clause+` ORDER BY name,id LIMIT ? OFFSET ?`, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	branches := make([]models.BranchRecord, 0)
	for rows.Next() {
		var branch models.BranchRecord
		if err := rows.Scan(&branch.ID, &branch.CompanyID, &branch.Name, &branch.City, &branch.Code, &branch.Address, &branch.IsActive, &branch.CreatedAt, &branch.UpdatedAt); err != nil {
			return nil, 0, err
		}
		branches = append(branches, branch)
	}
	return branches, total, rows.Err()
}

func (r *BranchRepository) Get(companyID, id uint64) (*models.BranchRecord, error) {
	var branch models.BranchRecord
	err := r.DB.QueryRow(`SELECT id,company_id,name,city,code,address,is_active,created_at,updated_at FROM branches WHERE company_id=? AND id=?`, companyID, id).
		Scan(&branch.ID, &branch.CompanyID, &branch.Name, &branch.City, &branch.Code, &branch.Address, &branch.IsActive, &branch.CreatedAt, &branch.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &branch, nil
}

func (r *BranchRepository) Save(companyID, id uint64, branch models.BranchRecord) (uint64, error) {
	if id != 0 {
		result, err := r.DB.Exec(`UPDATE branches SET name=?,city=?,address=?,updated_at=CURRENT_TIMESTAMP WHERE company_id=? AND id=?`, branch.Name, branch.City, branch.Address, companyID, id)
		if err != nil {
			return 0, err
		}
		rows, err := result.RowsAffected()
		if err != nil {
			return 0, err
		}
		if rows == 0 {
			if _, err := r.Get(companyID, id); err != nil {
				return 0, err
			}
		}
		return id, nil
	}

	tx, err := r.DB.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	code, err := branchCode(tx, branch.Name)
	if err != nil {
		return 0, err
	}
	result, err := tx.Exec(`INSERT INTO branches(company_id,name,city,code,address,is_active,created_at,updated_at) VALUES(?,?,?,?,?,1,CURRENT_TIMESTAMP,CURRENT_TIMESTAMP)`, companyID, branch.Name, branch.City, code, branch.Address)
	if err != nil {
		return 0, err
	}
	insertID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return uint64(insertID), nil
}

func (r *BranchRepository) SetActive(companyID, id uint64, active bool) error {
	result, err := r.DB.Exec(`UPDATE branches SET is_active=?,updated_at=CURRENT_TIMESTAMP WHERE company_id=? AND id=?`, active, companyID, id)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil || rows != 0 {
		return err
	}
	_, err = r.Get(companyID, id)
	return err
}

// Branch codes are unique across all companies in the shared POS schema.
func branchCode(tx *sql.Tx, name string) (string, error) {
	clean := strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsSpace(r) {
			return r
		}
		return -1
	}, name)
	words := strings.Fields(clean)
	slug := "BRN"
	if len(words) > 1 {
		initials := make([]rune, 0, 3)
		for _, word := range words {
			if len(initials) == 3 {
				break
			}
			initials = append(initials, []rune(word)[0])
		}
		slug = strings.ToUpper(string(initials))
	} else if len(words) == 1 {
		runes := []rune(words[0])
		if len(runes) > 3 {
			runes = runes[:3]
		}
		slug = strings.ToUpper(string(runes))
	}
	prefix := "BRN-" + slug + "-"
	var count int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM branches WHERE code LIKE ?`, prefix+"%").Scan(&count); err != nil {
		return "", err
	}
	for next := count + 1; ; next++ {
		sequence := strconv.Itoa(next)
		code := prefix + strings.Repeat("0", max(0, 3-len(sequence))) + sequence
		var exists int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM branches WHERE code=?`, code).Scan(&exists); err != nil {
			return "", err
		}
		if exists == 0 {
			return code, nil
		}
	}
}
