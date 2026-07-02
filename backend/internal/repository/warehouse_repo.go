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

type WarehouseRepo struct{ pool *pgxpool.Pool }

func NewWarehouseRepo(pool *pgxpool.Pool) *WarehouseRepo { return &WarehouseRepo{pool} }

func scanWarehouse(row pgx.Row) (model.Warehouse, error) {
	var w model.Warehouse
	err := row.Scan(&w.ID, &w.Code, &w.Name, &w.City, &w.CreatedAt)
	return w, err
}

func (r *WarehouseRepo) List(ctx context.Context) ([]model.Warehouse, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, code, name, city, created_at FROM warehouses ORDER BY city, code`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.Warehouse{}
	for rows.Next() {
		w, err := scanWarehouse(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

func (r *WarehouseRepo) Create(ctx context.Context, in model.WarehouseInput) (model.Warehouse, error) {
	w, err := scanWarehouse(r.pool.QueryRow(ctx,
		`INSERT INTO warehouses (code, name, city) VALUES ($1,$2,$3) RETURNING id, code, name, city, created_at`,
		in.Code, in.Name, in.City))
	if isUniqueViolation(err) {
		return w, apperr.Wrap(apperr.ErrConflict, "branch code already exists")
	}
	return w, err
}

func (r *WarehouseRepo) Update(ctx context.Context, id string, in model.WarehouseInput) (model.Warehouse, error) {
	w, err := scanWarehouse(r.pool.QueryRow(ctx,
		`UPDATE warehouses SET code=$1, name=$2, city=$3 WHERE id=$4 RETURNING id, code, name, city, created_at`,
		in.Code, in.Name, in.City, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return w, apperr.ErrNotFound
	}
	if isUniqueViolation(err) {
		return w, apperr.Wrap(apperr.ErrConflict, "branch code already exists")
	}
	return w, err
}

func (r *WarehouseRepo) Delete(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM warehouses WHERE id=$1`, id)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" { // locations still reference it
		return apperr.Wrap(apperr.ErrConflict, "branch has locations and cannot be deleted")
	}
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return apperr.ErrNotFound
	}
	return nil
}
