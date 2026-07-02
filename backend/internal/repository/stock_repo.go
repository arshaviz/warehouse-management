package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"warehouse/internal/apperr"
	"warehouse/internal/model"
)

type StockRepo struct{ pool *pgxpool.Pool }

func NewStockRepo(pool *pgxpool.Pool) *StockRepo { return &StockRepo{pool} }

func (r *StockRepo) ItemExists(ctx context.Context, id string) bool {
	var ok bool
	_ = r.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM items WHERE id=$1 AND deleted_at IS NULL)`, id).Scan(&ok)
	return ok
}

func (r *StockRepo) LocationExists(ctx context.Context, id string) bool {
	var ok bool
	_ = r.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM locations WHERE id=$1)`, id).Scan(&ok)
	return ok
}

// Qty returns current quantity of an item at a location (0 if no row).
func (r *StockRepo) Qty(ctx context.Context, itemID, locationID string) (int, error) {
	var qty int
	err := r.pool.QueryRow(ctx,
		`SELECT COALESCE((SELECT qty FROM stock WHERE item_id=$1 AND location_id=$2), 0)`,
		itemID, locationID).Scan(&qty)
	return qty, err
}

func (r *StockRepo) ListByItem(ctx context.Context, itemID string) ([]model.StockLine, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT l.id, l.code, l.zone, COALESCE(w.code,''), COALESCE(w.name,''), s.qty, s.updated_at
		 FROM stock s JOIN locations l ON l.id = s.location_id
		 LEFT JOIN warehouses w ON w.id = l.warehouse_id
		 WHERE s.item_id=$1 ORDER BY w.code, l.code`, itemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.StockLine{}
	for rows.Next() {
		var sl model.StockLine
		if err := rows.Scan(&sl.LocationID, &sl.LocationCode, &sl.Zone, &sl.WarehouseCode, &sl.WarehouseName, &sl.Qty, &sl.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, sl)
	}
	return out, rows.Err()
}

// Receive adds qty to a location and records a RECEIVE transaction, atomically.
func (r *StockRepo) Receive(ctx context.Context, in model.ReceiveInput, username string) error {
	return r.tx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx,
			`INSERT INTO stock (item_id, location_id, qty) VALUES ($1,$2,$3)
			 ON CONFLICT (item_id, location_id) DO UPDATE SET qty = stock.qty + EXCLUDED.qty, updated_at=now()`,
			in.ItemID, in.LocationID, in.Qty); err != nil {
			return err
		}
		return insertTx(ctx, tx, in.ItemID, in.LocationID, "RECEIVE", in.Qty, in.Note, username)
	})
}

// Transfer moves qty between two locations atomically; the source must hold enough.
func (r *StockRepo) Transfer(ctx context.Context, in model.TransferInput, username string) error {
	return r.tx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx,
			`UPDATE stock SET qty = qty - $3, updated_at=now()
			 WHERE item_id=$1 AND location_id=$2 AND qty >= $3`,
			in.ItemID, in.FromLocationID, in.Qty)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return apperr.Wrap(apperr.ErrInsufficient, "insufficient stock at source location")
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO stock (item_id, location_id, qty) VALUES ($1,$2,$3)
			 ON CONFLICT (item_id, location_id) DO UPDATE SET qty = stock.qty + EXCLUDED.qty, updated_at=now()`,
			in.ItemID, in.ToLocationID, in.Qty); err != nil {
			return err
		}
		if err := insertTx(ctx, tx, in.ItemID, in.FromLocationID, "TRANSFER_OUT", -in.Qty, in.Note, username); err != nil {
			return err
		}
		return insertTx(ctx, tx, in.ItemID, in.ToLocationID, "TRANSFER_IN", in.Qty, in.Note, username)
	})
}

// Issue removes qty from a location (goods leaving the warehouse), recording an ISSUE transaction.
func (r *StockRepo) Issue(ctx context.Context, in model.IssueInput, username string) error {
	return r.tx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx,
			`UPDATE stock SET qty = qty - $3, updated_at=now()
			 WHERE item_id=$1 AND location_id=$2 AND qty >= $3`,
			in.ItemID, in.LocationID, in.Qty)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return apperr.Wrap(apperr.ErrInsufficient, "insufficient stock at location")
		}
		return insertTx(ctx, tx, in.ItemID, in.LocationID, "ISSUE", -in.Qty, in.Note, username)
	})
}

// Adjust sets an absolute quantity and records the signed delta.
func (r *StockRepo) Adjust(ctx context.Context, in model.AdjustInput, username string) error {
	return r.tx(ctx, func(tx pgx.Tx) error {
		var current int
		if err := tx.QueryRow(ctx,
			`SELECT COALESCE((SELECT qty FROM stock WHERE item_id=$1 AND location_id=$2),0)`,
			in.ItemID, in.LocationID).Scan(&current); err != nil {
			return err
		}
		delta := in.NewQty - current
		if _, err := tx.Exec(ctx,
			`INSERT INTO stock (item_id, location_id, qty) VALUES ($1,$2,$3)
			 ON CONFLICT (item_id, location_id) DO UPDATE SET qty = EXCLUDED.qty, updated_at=now()`,
			in.ItemID, in.LocationID, in.NewQty); err != nil {
			return err
		}
		return insertTx(ctx, tx, in.ItemID, in.LocationID, "ADJUST", delta, in.Note, username)
	})
}

func (r *StockRepo) TransactionsByItem(ctx context.Context, itemID string, page, limit int) ([]model.Transaction, int, error) {
	var total int
	if err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM stock_transactions WHERE item_id=$1`, itemID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.pool.Query(ctx,
		`SELECT t.id, t.item_id, t.location_id, l.code, COALESCE(w.code,''), COALESCE(w.name,''),
		        t.type, t.qty_change, t.note, t.username, t.created_at
		 FROM stock_transactions t JOIN locations l ON l.id=t.location_id
		 LEFT JOIN warehouses w ON w.id=l.warehouse_id
		 WHERE t.item_id=$1 ORDER BY t.created_at DESC LIMIT $2 OFFSET $3`,
		itemID, limit, (page-1)*limit)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out, err := scanTransactions(rows)
	return out, total, err
}

// TransactionsGlobal lists the audit log, optionally filtered by type, item, and/or branch.
func (r *StockRepo) TransactionsGlobal(ctx context.Context, typ, itemID, warehouseID string, page, limit int) ([]model.Transaction, int, error) {
	where := ` WHERE ($1='' OR t.type=$1) AND ($2='' OR t.item_id=$2::uuid) AND ($3='' OR l.warehouse_id=$3::uuid)`
	args := []any{typ, itemID, warehouseID}
	var total int
	countSQL := `SELECT COUNT(*) FROM stock_transactions t JOIN locations l ON l.id=t.location_id` + where
	if err := r.pool.QueryRow(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	sql := `SELECT t.id, t.item_id, i.name, i.sku, t.location_id, l.code, COALESCE(w.code,''), COALESCE(w.name,''),
		       t.type, t.qty_change, t.note, t.username, t.created_at
		FROM stock_transactions t
		JOIN items i ON i.id=t.item_id
		JOIN locations l ON l.id=t.location_id
		LEFT JOIN warehouses w ON w.id=l.warehouse_id` + where +
		` ORDER BY t.created_at DESC LIMIT $4 OFFSET $5`
	args = append(args, limit, (page-1)*limit)
	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []model.Transaction{}
	for rows.Next() {
		var t model.Transaction
		if err := rows.Scan(&t.ID, &t.ItemID, &t.ItemName, &t.SKU, &t.LocationID, &t.LocationCode,
			&t.WarehouseCode, &t.WarehouseName, &t.Type, &t.QtyChange, &t.Note, &t.User, &t.CreatedAt); err != nil {
			return nil, 0, err
		}
		out = append(out, t)
	}
	return out, total, rows.Err()
}

// --- helpers ---

func (r *StockRepo) tx(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) // no-op if committed
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func insertTx(ctx context.Context, tx pgx.Tx, itemID, locationID, typ string, qtyChange int, note, username string) error {
	_, err := tx.Exec(ctx,
		`INSERT INTO stock_transactions (item_id, location_id, type, qty_change, note, username)
		 VALUES ($1,$2,$3,$4,$5,$6)`,
		itemID, locationID, typ, qtyChange, note, username)
	return err
}

func scanTransactions(rows pgx.Rows) ([]model.Transaction, error) {
	out := []model.Transaction{}
	for rows.Next() {
		var t model.Transaction
		if err := rows.Scan(&t.ID, &t.ItemID, &t.LocationID, &t.LocationCode, &t.WarehouseCode, &t.WarehouseName,
			&t.Type, &t.QtyChange, &t.Note, &t.User, &t.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}
