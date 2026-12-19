package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/Johnny-Fingers/budgeteate/internal/domain"
)

type CatalogRepository struct {
	db *sql.DB
}

func NewCatalogRepository(db *sql.DB) *CatalogRepository {
	return &CatalogRepository{db: db}
}

func (r *CatalogRepository) CreateArea(ctx context.Context, name string, sortOrder int, isSavings bool) (domain.Area, error) {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO areas (name, sort_order, is_savings) VALUES (?, ?, ?)
	`, name, sortOrder, boolToInt(isSavings))
	if err != nil {
		if isUniqueConstraintErr(err) {
			return domain.Area{}, domain.DuplicateErrorf("area %q already exists", name)
		}
		return domain.Area{}, fmt.Errorf("insert area: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return domain.Area{}, fmt.Errorf("area last insert id: %w", err)
	}
	return r.GetAreaByID(ctx, id)
}

func (r *CatalogRepository) GetAreaByID(ctx context.Context, id int64) (domain.Area, error) {
	var a domain.Area
	var active, savings int
	err := r.db.QueryRowContext(ctx, `
		SELECT id, name, sort_order, is_active, is_savings, created_at, updated_at
		FROM areas WHERE id = ?
	`, id).Scan(&a.ID, &a.Name, &a.SortOrder, &active, &savings, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return domain.Area{}, mapNotFound(err, fmt.Sprintf("area %d not found", id))
	}
	a.IsActive = active == 1
	a.IsSavings = savings == 1
	return a, nil
}

func (r *CatalogRepository) UpdateArea(ctx context.Context, id int64, name string, sortOrder int, isActive bool, isSavings bool) (domain.Area, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE areas
		SET name = ?, sort_order = ?, is_active = ?, is_savings = ?, updated_at = strftime('%Y-%m-%dT%H:%M:%fZ', 'now')
		WHERE id = ?
	`, name, sortOrder, boolToInt(isActive), boolToInt(isSavings), id)
	if err != nil {
		if isUniqueConstraintErr(err) {
			return domain.Area{}, domain.DuplicateErrorf("area %q already exists", name)
		}
		return domain.Area{}, fmt.Errorf("update area %d: %w", id, err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return domain.Area{}, domain.NotFoundErrorf("area %d not found", id)
	}
	return r.GetAreaByID(ctx, id)
}

func (r *CatalogRepository) SetAreaActive(ctx context.Context, id int64, active bool) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE areas
		SET is_active = ?, updated_at = strftime('%Y-%m-%dT%H:%M:%fZ', 'now')
		WHERE id = ?
	`, boolToInt(active), id)
	if err != nil {
		return fmt.Errorf("set area active %d: %w", id, err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return domain.NotFoundErrorf("area %d not found", id)
	}
	return nil
}

func (r *CatalogRepository) CreateItem(ctx context.Context, areaID int64, name string, sortOrder int) (domain.Item, error) {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO items (area_id, name, sort_order) VALUES (?, ?, ?)
	`, areaID, name, sortOrder)
	if err != nil {
		if isUniqueConstraintErr(err) {
			return domain.Item{}, domain.DuplicateErrorf("item %q already exists in area %d", name, areaID)
		}
		if isForeignKeyErr(err) {
			return domain.Item{}, domain.NotFoundErrorf("area %d not found", areaID)
		}
		return domain.Item{}, fmt.Errorf("insert item: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return domain.Item{}, fmt.Errorf("item last insert id: %w", err)
	}
	return r.GetItemByID(ctx, id)
}

func (r *CatalogRepository) GetItemByID(ctx context.Context, id int64) (domain.Item, error) {
	var it domain.Item
	var active int
	err := r.db.QueryRowContext(ctx, `
		SELECT i.id, i.area_id, a.name, i.name, i.sort_order, i.is_active, i.created_at, i.updated_at
		FROM items i
		JOIN areas a ON a.id = i.area_id
		WHERE i.id = ?
	`, id).Scan(&it.ID, &it.AreaID, &it.AreaName, &it.Name, &it.SortOrder, &active, &it.CreatedAt, &it.UpdatedAt)
	if err != nil {
		return domain.Item{}, mapNotFound(err, fmt.Sprintf("item %d not found", id))
	}
	it.IsActive = active == 1
	return it, nil
}

func (r *CatalogRepository) UpdateItem(ctx context.Context, id int64, areaID int64, name string, sortOrder int, isActive bool) (domain.Item, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE items
		SET area_id = ?, name = ?, sort_order = ?, is_active = ?, updated_at = strftime('%Y-%m-%dT%H:%M:%fZ', 'now')
		WHERE id = ?
	`, areaID, name, sortOrder, boolToInt(isActive), id)
	if err != nil {
		if isUniqueConstraintErr(err) {
			return domain.Item{}, domain.DuplicateErrorf("item %q already exists in area %d", name, areaID)
		}
		if isForeignKeyErr(err) {
			return domain.Item{}, domain.NotFoundErrorf("area %d not found", areaID)
		}
		return domain.Item{}, fmt.Errorf("update item %d: %w", id, err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return domain.Item{}, domain.NotFoundErrorf("item %d not found", id)
	}
	return r.GetItemByID(ctx, id)
}

func (r *CatalogRepository) SetItemActive(ctx context.Context, id int64, active bool) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE items
		SET is_active = ?, updated_at = strftime('%Y-%m-%dT%H:%M:%fZ', 'now')
		WHERE id = ?
	`, boolToInt(active), id)
	if err != nil {
		return fmt.Errorf("set item active %d: %w", id, err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return domain.NotFoundErrorf("item %d not found", id)
	}
	return nil
}

func (r *CatalogRepository) ListAreasWithItems(ctx context.Context, includeInactive bool) ([]domain.AreaWithItems, error) {
	areaQuery := `
		SELECT id, name, sort_order, is_active, is_savings, created_at, updated_at
		FROM areas
	`
	if !includeInactive {
		areaQuery += ` WHERE is_active = 1`
	}
	areaQuery += ` ORDER BY sort_order ASC, name ASC`

	rows, err := r.db.QueryContext(ctx, areaQuery)
	if err != nil {
		return nil, fmt.Errorf("list areas: %w", err)
	}
	defer rows.Close()

	var result []domain.AreaWithItems
	indexByAreaID := make(map[int64]int)

	for rows.Next() {
		var a domain.Area
		var active, savings int
		if err := rows.Scan(&a.ID, &a.Name, &a.SortOrder, &active, &savings, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan area: %w", err)
		}
		a.IsActive = active == 1
		a.IsSavings = savings == 1
		indexByAreaID[a.ID] = len(result)
		result = append(result, domain.AreaWithItems{
			Area:  a,
			Items: []domain.Item{},
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate areas: %w", err)
	}
	if len(result) == 0 {
		return []domain.AreaWithItems{}, nil
	}

	itemQuery := `
		SELECT i.id, i.area_id, a.name, i.name, i.sort_order, i.is_active, i.created_at, i.updated_at
		FROM items i
		JOIN areas a ON a.id = i.area_id
	`
	if !includeInactive {
		itemQuery += ` WHERE i.is_active = 1 AND a.is_active = 1`
	}
	itemQuery += ` ORDER BY i.sort_order ASC, i.name ASC`

	itemRows, err := r.db.QueryContext(ctx, itemQuery)
	if err != nil {
		return nil, fmt.Errorf("list items: %w", err)
	}
	defer itemRows.Close()

	for itemRows.Next() {
		var it domain.Item
		var active int
		if err := itemRows.Scan(&it.ID, &it.AreaID, &it.AreaName, &it.Name, &it.SortOrder, &active, &it.CreatedAt, &it.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan item: %w", err)
		}
		it.IsActive = active == 1
		if idx, ok := indexByAreaID[it.AreaID]; ok {
			result[idx].Items = append(result[idx].Items, it)
		}
	}
	if err := itemRows.Err(); err != nil {
		return nil, fmt.Errorf("iterate items: %w", err)
	}

	return result, nil
}

// ListActiveItems returns a flat slice of active items belonging to active areas.
func (r *CatalogRepository) ListActiveItems(ctx context.Context) ([]domain.Item, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT i.id, i.area_id, a.name, i.name, i.sort_order, i.is_active, i.created_at, i.updated_at
		FROM items i
		JOIN areas a ON a.id = i.area_id
		WHERE i.is_active = 1 AND a.is_active = 1
		ORDER BY a.sort_order ASC, a.name ASC, i.sort_order ASC, i.name ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("list active items: %w", err)
	}
	defer rows.Close()

	items := []domain.Item{}
	for rows.Next() {
		var it domain.Item
		var active int
		if err := rows.Scan(&it.ID, &it.AreaID, &it.AreaName, &it.Name, &it.SortOrder, &active, &it.CreatedAt, &it.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan active item: %w", err)
		}
		it.IsActive = active == 1
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate active items: %w", err)
	}
	return items, nil
}

// FindItemsByName performs a normalized (lowercase, accent-folded) search across active items.
func (r *CatalogRepository) FindItemsByName(ctx context.Context, query string) ([]domain.Item, error) {
	needle := normalizeSearchText(query)
	if needle == "" {
		return []domain.Item{}, nil
	}

	all, err := r.ListActiveItems(ctx)
	if err != nil {
		return nil, err
	}

	var exact, partial []domain.Item
	for _, it := range all {
		normItem := normalizeSearchText(it.Name)
		normFull := normalizeSearchText(it.AreaName + " " + it.Name)
		if normItem == needle {
			exact = append(exact, it)
		} else if strings.Contains(normItem, needle) || strings.Contains(normFull, needle) {
			partial = append(partial, it)
		}
	}
	if len(exact) > 0 {
		return exact, nil
	}
	if partial == nil {
		return []domain.Item{}, nil
	}
	return partial, nil
}

func normalizeSearchText(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	replacer := strings.NewReplacer(
		"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n",
	)
	return replacer.Replace(s)
}
