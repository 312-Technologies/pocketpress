package store

import (
	"context"
	"database/sql"
)

// Only fixed column, table and ordering expressions from the functions below
// enter these queries. Page values are always bound parameters.
func publicCollectionPage[T any](ctx context.Context, db *sql.DB, columns, from, order string, page, size int, scan func(rowScanner) (T, error)) ([]T, int, error) {
	var total int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+from).Scan(&total); err != nil {
		return nil, 0, err
	}
	items := make([]T, 0)
	if total == 0 || page-1 > (total-1)/size {
		return items, total, nil
	}
	rows, err := db.QueryContext(ctx, "SELECT "+columns+" FROM "+from+" ORDER BY "+order+" LIMIT ? OFFSET ?", size, (page-1)*size)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	for rows.Next() {
		item, err := scan(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}
func ListCategoryPage(ctx context.Context, db *sql.DB, page, size int) ([]Category, int, error) {
	return publicCollectionPage(ctx, db, "id,name,slug,description,created_at,updated_at", "categories", "name COLLATE NOCASE ASC,id ASC", page, size, scanCategory)
}
func ListTagPage(ctx context.Context, db *sql.DB, page, size int) ([]Tag, int, error) {
	return publicCollectionPage(ctx, db, "id,name,slug,created_at,updated_at", "tags", "name COLLATE NOCASE ASC,id ASC", page, size, scanTag)
}
func ListActiveUserPage(ctx context.Context, db *sql.DB, page, size int) ([]User, int, error) {
	return publicCollectionPage(ctx, db, userSelectColumns, "users WHERE active = 1", "created_at ASC,id ASC", page, size, scanUserRow)
}
