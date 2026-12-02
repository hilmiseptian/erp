package repositories

import (
	"database/sql"
	"strconv"
	"strings"
	"unicode"

	"erp-api/models"
)

type CategoryRepository struct{ DB *sql.DB }

func NewCategoryRepository(db *sql.DB) *CategoryRepository { return &CategoryRepository{DB: db} }

func (r *CategoryRepository) Branches(companyID uint64) ([]models.Branch, error) {
	rows, err := r.DB.Query(`SELECT id,name,code FROM branches WHERE company_id=? ORDER BY name,id`, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]models.Branch, 0)
	for rows.Next() {
		var b models.Branch
		if err := rows.Scan(&b.ID, &b.Name, &b.Code); err != nil {
			return nil, err
		}
		result = append(result, b)
	}
	return result, rows.Err()
}

func (r *CategoryRepository) BranchAvailable(companyID, branchID uint64) (bool, error) {
	var count int
	err := r.DB.QueryRow(`SELECT COUNT(*) FROM branches WHERE company_id=? AND id=?`, companyID, branchID).Scan(&count)
	return count > 0, err
}

func (r *CategoryRepository) List(companyID uint64, status string) ([]models.Category, error) {
	query := `SELECT c.id,c.company_id,c.name,c.code,c.is_active,c.sort_order,c.created_at,c.updated_at FROM categories c WHERE c.company_id=?`
	args := []any{companyID}
	if status == "active" || status == "inactive" {
		query += ` AND c.is_active=?`
		args = append(args, status == "active")
	}
	query += ` ORDER BY c.sort_order,c.name,c.id`
	rows, err := r.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]models.Category, 0)
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.CompanyID, &c.Name, &c.Code, &c.IsActive, &c.SortOrder, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		c.Branches = []models.Branch{}
		result = append(result, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range result {
		branchRows, err := r.DB.Query(`SELECT b.id,b.name,b.code FROM branch_category bc JOIN branches b ON b.id=bc.branch_id WHERE bc.category_id=? AND b.company_id=? ORDER BY b.name,b.id`, result[i].ID, companyID)
		if err != nil {
			return nil, err
		}
		for branchRows.Next() {
			var b models.Branch
			if err := branchRows.Scan(&b.ID, &b.Name, &b.Code); err != nil {
				branchRows.Close()
				return nil, err
			}
			result[i].Branches = append(result[i].Branches, b)
		}
		if err := branchRows.Err(); err != nil {
			branchRows.Close()
			return nil, err
		}
		branchRows.Close()
	}
	return result, nil
}

func (r *CategoryRepository) Get(companyID, id uint64) (*models.Category, error) {
	items, err := r.List(companyID, "")
	if err != nil {
		return nil, err
	}
	for i := range items {
		if items[i].ID == id {
			return &items[i], nil
		}
	}
	return nil, sql.ErrNoRows
}

func (r *CategoryRepository) Save(companyID, id uint64, item models.Category, branchIDs []uint64) error {
	tx, err := r.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if id == 0 {
		code, err := categoryCode(tx, item.Name)
		if err != nil {
			return err
		}
		res, err := tx.Exec(`INSERT INTO categories(company_id,name,code,is_active,sort_order) VALUES(?,?,?,?,?)`, companyID, item.Name, code, item.IsActive, item.SortOrder)
		if err != nil {
			return err
		}
		newID, err := res.LastInsertId()
		if err != nil {
			return err
		}
		id = uint64(newID)
	} else {
		res, err := tx.Exec(`UPDATE categories SET name=?,is_active=?,sort_order=? WHERE company_id=? AND id=?`, item.Name, item.IsActive, item.SortOrder, companyID, id)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if n == 0 {
			var count int
			if err := tx.QueryRow(`SELECT COUNT(*) FROM categories WHERE company_id=? AND id=?`, companyID, id).Scan(&count); err != nil {
				return err
			}
			if count == 0 {
				return sql.ErrNoRows
			}
		}
	}
	if _, err = tx.Exec(`DELETE bc FROM branch_category bc JOIN categories c ON c.id=bc.category_id WHERE c.company_id=? AND bc.category_id=?`, companyID, id); err != nil {
		return err
	}
	for _, branchID := range branchIDs {
		if _, err = tx.Exec(`INSERT INTO branch_category(branch_id,category_id) SELECT id,? FROM branches WHERE id=? AND company_id=?`, id, branchID, companyID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func categoryCode(tx *sql.Tx, name string) (string, error) {
	clean := strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsSpace(r) {
			return r
		}
		return -1
	}, name)
	words := strings.Fields(clean)
	slug := "CAT"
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
	prefix := "CAT-" + slug + "-"
	var count int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM categories WHERE code LIKE ?`, prefix+"%").Scan(&count); err != nil {
		return "", err
	}
	for next := count + 1; ; next++ {
		code := prefix + strings.Repeat("0", max(0, 3-len(strconv.Itoa(next)))) + strconv.Itoa(next)
		var exists int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM categories WHERE code=?`, code).Scan(&exists); err != nil {
			return "", err
		}
		if exists == 0 {
			return code, nil
		}
	}
}

func (r *CategoryRepository) SetActive(companyID, id uint64, active bool) error {
	res, err := r.DB.Exec(`UPDATE categories SET is_active=? WHERE company_id=? AND id=?`, active, companyID, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		_, err = r.Get(companyID, id)
	}
	return err
}

func (r *CategoryRepository) SubCategoryList(companyID uint64, categoryID uint64, status string) ([]models.SubCategory, error) {
	query := `SELECT s.id,s.company_id,s.category_id,c.name,s.name,s.is_active,s.created_at,s.updated_at FROM sub_categories s JOIN categories c ON c.id=s.category_id WHERE s.company_id=? AND c.company_id=?`
	args := []any{companyID, companyID}
	if categoryID > 0 {
		query += ` AND s.category_id=?`
		args = append(args, categoryID)
	}
	if status == "active" || status == "inactive" {
		query += ` AND s.is_active=?`
		args = append(args, status == "active")
	}
	query += ` ORDER BY c.name,s.name,s.id`
	rows, err := r.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]models.SubCategory, 0)
	for rows.Next() {
		var s models.SubCategory
		if err := rows.Scan(&s.ID, &s.CompanyID, &s.CategoryID, &s.CategoryName, &s.Name, &s.IsActive, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, s)
	}
	return result, rows.Err()
}

func (r *CategoryRepository) GetSubCategory(companyID, id uint64) (*models.SubCategory, error) {
	items, err := r.SubCategoryList(companyID, 0, "")
	if err != nil {
		return nil, err
	}
	for i := range items {
		if items[i].ID == id {
			return &items[i], nil
		}
	}
	return nil, sql.ErrNoRows
}

func (r *CategoryRepository) SubCategoryHasItems(companyID, subCategoryID uint64) (bool, error) {
	var count int
	err := r.DB.QueryRow(`SELECT COUNT(*) FROM items WHERE company_id=? AND sub_category_id=?`, companyID, subCategoryID).Scan(&count)
	return count > 0, err
}

func (r *CategoryRepository) CategoryAvailable(companyID, categoryID uint64) (bool, error) {
	var n int
	err := r.DB.QueryRow(`SELECT COUNT(*) FROM categories WHERE id=? AND company_id=? AND is_active=1`, categoryID, companyID).Scan(&n)
	return n > 0, err
}

func (r *CategoryRepository) SaveSubCategory(companyID, id uint64, item models.SubCategory) error {
	if id == 0 {
		_, err := r.DB.Exec(`INSERT INTO sub_categories(company_id,category_id,name,is_active) VALUES(?,?,?,?)`, companyID, item.CategoryID, item.Name, item.IsActive)
		return err
	}
	res, err := r.DB.Exec(`UPDATE sub_categories s JOIN categories c ON c.id=s.category_id SET s.category_id=?,s.name=?,s.is_active=? WHERE s.company_id=? AND s.id=? AND c.company_id=?`, item.CategoryID, item.Name, item.IsActive, companyID, id, companyID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		_, err = r.GetSubCategory(companyID, id)
	}
	return err
}

func (r *CategoryRepository) SetSubCategoryActive(companyID, id uint64, active bool) error {
	res, err := r.DB.Exec(`UPDATE sub_categories SET is_active=? WHERE company_id=? AND id=?`, active, companyID, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		_, err = r.GetSubCategory(companyID, id)
	}
	return err
}
