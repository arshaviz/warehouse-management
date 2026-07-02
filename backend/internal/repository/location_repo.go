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

type LocationRepo struct{ pool *pgxpool.Pool }

func NewLocationRepo(pool *pgxpool.Pool) *LocationRepo { return &LocationRepo{pool} }

// locationSelect joins the owning branch so every location carries its warehouse.
const locationSelect = `
SELECT l.id, l.code, l.zone, l.type, COALESCE(l.warehouse_id::text,''),
       COALESCE(w.code,''), COALESCE(w.name,''), l.created_at, l.updated_at
FROM locations l
LEFT JOIN warehouses w ON w.id = l.warehouse_id`

func scanLocation(row pgx.Row) (model.Location, error) {
	var l model.Location
	err := row.Scan(&l.ID, &l.Code, &l.Zone, &l.Type, &l.WarehouseID,
		&l.WarehouseCode, &l.WarehouseName, &l.CreatedAt, &l.UpdatedAt)
	return l, err
}

func (r *LocationRepo) List(ctx context.Context) ([]model.Location, error) {
	rows, err := r.pool.Query(ctx, locationSelect+" ORDER BY w.code, l.code")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.Location{}
	for rows.Next() {
		l, err := scanLocation(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func (r *LocationRepo) Create(ctx context.Context, in model.LocationInput) (model.Location, error) {
	var id string
	err := r.pool.QueryRow(ctx,
		`INSERT INTO locations (code, zone, type, warehouse_id) VALUES ($1,$2,$3,NULLIF($4,'')::uuid) RETURNING id`,
		in.Code, in.Zone, in.Type, in.WarehouseID).Scan(&id)
	if isUniqueViolation(err) {
		return model.Location{}, apperr.Wrap(apperr.ErrConflict, "location code already exists")
	}
	if err != nil {
		return model.Location{}, err
	}
	return scanLocation(r.pool.QueryRow(ctx, locationSelect+" WHERE l.id=$1", id))
}

func (r *LocationRepo) Update(ctx context.Context, id string, in model.LocationInput) (model.Location, error) {
	tag, err := r.pool.Exec(ctx,
		`UPDATE locations SET code=$1, zone=$2, type=$3, warehouse_id=NULLIF($4,'')::uuid, updated_at=now() WHERE id=$5`,
		in.Code, in.Zone, in.Type, in.WarehouseID, id)
	if isUniqueViolation(err) {
		return model.Location{}, apperr.Wrap(apperr.ErrConflict, "location code already exists")
	}
	if err != nil {
		return model.Location{}, err
	}
	if tag.RowsAffected() == 0 {
		return model.Location{}, apperr.ErrNotFound
	}
	l, err := scanLocation(r.pool.QueryRow(ctx, locationSelect+" WHERE l.id=$1", id))
	if errors.Is(err, pgx.ErrNoRows) {
		return l, apperr.ErrNotFound
	}
	if isUniqueViolation(err) {
		return l, apperr.Wrap(apperr.ErrConflict, "location code already exists")
	}
	return l, err
}

func (r *LocationRepo) Delete(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM locations WHERE id=$1`, id)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" { // FK violation: stock references it
		return apperr.Wrap(apperr.ErrConflict, "location has stock and cannot be deleted")
	}
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return apperr.ErrNotFound
	}
	return nil
}
