package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"warehouse/internal/apperr"
	"warehouse/internal/model"
)

type RequestRepo struct{ pool *pgxpool.Pool }

func NewRequestRepo(pool *pgxpool.Pool) *RequestRepo { return &RequestRepo{pool} }

const requestSelect = `
SELECT r.id, r.type, r.status, COALESCE(r.item_id::text,''), COALESCE(i.name, r.item_name),
       COALESCE(r.location_id::text,''), COALESCE(l.code,''), COALESCE(w.code,''), COALESCE(w.name,''),
       r.qty, r.sku, r.category, r.unit,
       r.note, r.requested_by, r.reviewed_by, r.created_at, r.reviewed_at
FROM requests r
LEFT JOIN items i ON i.id = r.item_id
LEFT JOIN locations l ON l.id = r.location_id
LEFT JOIN warehouses w ON w.id = l.warehouse_id`

func scanRequest(row pgx.Row) (model.Request, error) {
	var r model.Request
	err := row.Scan(&r.ID, &r.Type, &r.Status, &r.ItemID, &r.ItemName, &r.LocationID, &r.LocationCode,
		&r.WarehouseCode, &r.WarehouseName, &r.Qty, &r.SKU, &r.Category, &r.Unit, &r.Note,
		&r.RequestedBy, &r.ReviewedBy, &r.CreatedAt, &r.ReviewedAt)
	return r, err
}

func (r *RequestRepo) Create(ctx context.Context, in model.RequestInput, requestedBy string) (model.Request, error) {
	var id string
	err := r.pool.QueryRow(ctx,
		`INSERT INTO requests (type, item_id, location_id, qty, sku, item_name, category, unit, note, requested_by)
		 VALUES ($1, NULLIF($2,'')::uuid, NULLIF($3,'')::uuid, $4, $5, $6, $7, $8, $9, $10)
		 RETURNING id`,
		in.Type, in.ItemID, in.LocationID, in.Qty, in.SKU, in.ItemName, in.Category, in.Unit, in.Note, requestedBy).
		Scan(&id)
	if err != nil {
		return model.Request{}, err
	}
	return r.Get(ctx, id)
}

func (r *RequestRepo) Get(ctx context.Context, id string) (model.Request, error) {
	req, err := scanRequest(r.pool.QueryRow(ctx, requestSelect+" WHERE r.id=$1", id))
	if errors.Is(err, pgx.ErrNoRows) {
		return req, apperr.ErrNotFound
	}
	return req, err
}

func (r *RequestRepo) List(ctx context.Context, status string, page, limit int) ([]model.Request, int, error) {
	where := " WHERE ($1='' OR r.status=$1)"
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM requests r`+where, status).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.pool.Query(ctx, requestSelect+where+" ORDER BY r.created_at DESC LIMIT $2 OFFSET $3",
		status, limit, (page-1)*limit)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []model.Request{}
	for rows.Next() {
		req, err := scanRequest(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, req)
	}
	return out, total, rows.Err()
}

// SetStatus marks a PENDING request as APPROVED/REJECTED. Returns ErrConflict if already reviewed.
func (r *RequestRepo) SetStatus(ctx context.Context, id, status, reviewedBy string) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE requests SET status=$1, reviewed_by=$2, reviewed_at=now()
		 WHERE id=$3 AND status='PENDING'`, status, reviewedBy, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return apperr.Wrap(apperr.ErrConflict, "request not found or already reviewed")
	}
	return nil
}
