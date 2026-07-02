// Package db handles the Postgres connection pool, migrations, and user seeding.
package db

import (
	"context"
	"fmt"
	"io/fs"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

// Connect opens a pool, retrying a few times while Postgres starts up.
func Connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	var pool *pgxpool.Pool
	var err error
	for i := 0; i < 15; i++ {
		pool, err = pgxpool.New(ctx, url)
		if err == nil {
			if err = pool.Ping(ctx); err == nil {
				return pool, nil
			}
			pool.Close()
		}
		time.Sleep(time.Second)
	}
	return nil, fmt.Errorf("connect postgres: %w", err)
}

// Migrate runs every embedded .sql file in filename order. Files must be idempotent.
func Migrate(ctx context.Context, pool *pgxpool.Pool, fsys fs.FS) error {
	entries, err := fs.Glob(fsys, "*.sql")
	if err != nil {
		return err
	}
	sort.Strings(entries)
	for _, name := range entries {
		sqlBytes, err := fs.ReadFile(fsys, name)
		if err != nil {
			return err
		}
		// Simple protocol allows multiple statements per file.
		if _, err := pool.Exec(ctx, string(sqlBytes), pgx.QueryExecModeSimpleProtocol); err != nil {
			return fmt.Errorf("migrate %s: %w", name, err)
		}
	}
	return nil
}

// SeedUsers inserts the demo admin/staff accounts if absent. Passwords are demo-only.
func SeedUsers(ctx context.Context, pool *pgxpool.Pool) error {
	users := []struct{ username, password, role string }{
		{"admin", "admin123", "admin"},
		{"staff", "staff123", "staff"},
	}
	for _, u := range users {
		hash, err := bcrypt.GenerateFromPassword([]byte(u.password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		_, err = pool.Exec(ctx,
			`INSERT INTO users (username, password_hash, role) VALUES ($1,$2,$3)
			 ON CONFLICT (username) DO NOTHING`,
			u.username, string(hash), u.role)
		if err != nil {
			return err
		}
	}
	return nil
}
