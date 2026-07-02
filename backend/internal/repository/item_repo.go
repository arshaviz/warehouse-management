package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"warehouse/internal/apperr"
	"warehouse/internal/model"
)

type ItemRepo struct{ pool *pgxpool.Pool }

func NewItemRepo(pool *pgxpool.Pool) *ItemRepo { return &ItemRepo{pool} }

// sortClause whitelists sortable columns to avoid SQL injection via the `sort` param.
func sortClause(sort string) string {
	switch sort {
	case "name":
		return "i.name ASC"
	case "-name":
		return "i.name DESC"
	case "sku":
		return "i.sku ASC"
	case "created_at":
		return "i.created_at ASC"
	case "-created_at":
		return "i.created_at DESC"
	case "total_qty":
		return "total_qty ASC"
	case "-total_qty":
		return "total_qty DESC"
	default:
		return "i.name ASC"
	}
}

const itemSelect = `
SELECT i.id, i.sku, i.name, i.category, i.unit, i.min_stock, i.created_at, i.updated_at,
       COALESCE(s.total, 0) AS total_qty
FROM items i
LEFT JOIN (SELECT item_id, SUM(qty) AS total FROM stock GROUP BY item_id) s ON s.item_id = i.id`

func scanItem(row pgx.Row) (model.Item, error) {
	var it model.Item
	err := row.Scan(&it.ID, &it.SKU, &it.Name, &it.Category, &it.Unit, &it.MinStock,
		&it.CreatedAt, &it.UpdatedAt, &it.TotalQty)
	return it, err
}

func (r *ItemRepo) List(ctx context.Context, f model.ItemFilter) ([]model.Item, int, error) {
	where := ` WHERE i.deleted_at IS NULL
		AND ($1 = '' OR i.category = $1)
		AND ($2 = '' OR i.name ILIKE '%'||$2||'%' OR i.sku ILIKE '%'||$2||'%')
		AND (NOT $3::bool OR COALESCE(s.total, 0) <= i.min_stock)`
	args := []any{f.Category, f.Search, f.LowStock}

	// total count (reuse join for low_stock filter)
	var total int
	countSQL := `SELECT COUNT(*) FROM items i
		LEFT JOIN (SELECT item_id, SUM(qty) AS total FROM stock GROUP BY item_id) s ON s.item_id = i.id` + where
	if err := r.pool.QueryRow(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	sql := itemSelect + where + " ORDER BY " + sortClause(f.Sort) + " LIMIT $4 OFFSET $5"
	args = append(args, f.Limit, (f.Page-1)*f.Limit)
	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := []model.Item{}
	for rows.Next() {
		it, err := scanItem(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, it)
	}
	return items, total, rows.Err()
}

func (r *ItemRepo) Get(ctx context.Context, id string) (model.Item, error) {
	row := r.pool.QueryRow(ctx, itemSelect+" WHERE i.id = $1 AND i.deleted_at IS NULL", id)
	it, err := scanItem(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return it, apperr.ErrNotFound
	}
	return it, err
}

func (r *ItemRepo) Create(ctx context.Context, in model.ItemInput) (model.Item, error) {
	row := r.pool.QueryRow(ctx,
		`INSERT INTO items (sku, name, category, unit, min_stock)
		 VALUES ($1,$2,$3,$4,$5)
		 RETURNING id, sku, name, category, unit, min_stock, created_at, updated_at, 0`,
		in.SKU, in.Name, in.Category, in.Unit, in.MinStock)
	it, err := scanItem(row)
	if isUniqueViolation(err) {
		return it, apperr.Wrap(apperr.ErrConflict, "SKU already exists")
	}
	return it, err
}

func (r *ItemRepo) Update(ctx context.Context, id string, in model.ItemInput) (model.Item, error) {
	row := r.pool.QueryRow(ctx,
		`UPDATE items SET sku=$1, name=$2, category=$3, unit=$4, min_stock=$5, updated_at=now()
		 WHERE id=$6 AND deleted_at IS NULL
		 RETURNING id, sku, name, category, unit, min_stock, created_at, updated_at,
		           COALESCE((SELECT SUM(qty) FROM stock WHERE item_id=$6), 0)`,
		in.SKU, in.Name, in.Category, in.Unit, in.MinStock, id)
	it, err := scanItem(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return it, apperr.ErrNotFound
	}
	if isUniqueViolation(err) {
		return it, apperr.Wrap(apperr.ErrConflict, "SKU already exists")
	}
	return it, err
}

func (r *ItemRepo) SoftDelete(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE items SET deleted_at=now(), updated_at=now() WHERE id=$1 AND deleted_at IS NULL`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return apperr.ErrNotFound
	}
	return nil
}

func (r *ItemRepo) Stats(ctx context.Context) (model.Stats, error) {
	var s model.Stats
	err := r.pool.QueryRow(ctx, `
		SELECT
			(SELECT COUNT(*) FROM items WHERE deleted_at IS NULL),
			(SELECT COUNT(DISTINCT category) FROM items WHERE deleted_at IS NULL),
			(SELECT COUNT(*) FROM locations),
			(SELECT COUNT(*) FROM items i WHERE i.deleted_at IS NULL
				AND COALESCE((SELECT SUM(qty) FROM stock WHERE item_id=i.id),0) <= i.min_stock)
	`).Scan(&s.TotalItems, &s.Categories, &s.Locations, &s.LowStock)
	return s, err
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
