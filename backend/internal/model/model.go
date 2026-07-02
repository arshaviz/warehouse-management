// Package model holds domain entities and request/response DTOs.
package model

import "time"

type Item struct {
	ID        string     `json:"id"`
	SKU       string     `json:"sku"`
	Name      string     `json:"name"`
	Category  string     `json:"category"`
	Unit      string     `json:"unit"`
	MinStock  int        `json:"min_stock"`
	TotalQty  int        `json:"total_qty"` // aggregated across locations (list/detail)
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}

type Warehouse struct {
	ID        string    `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	City      string    `json:"city"`
	CreatedAt time.Time `json:"created_at"`
}

type Location struct {
	ID            string    `json:"id"`
	Code          string    `json:"code"`
	Zone          string    `json:"zone"`
	Type          string    `json:"type"`
	WarehouseID   string    `json:"warehouse_id,omitempty"`
	WarehouseCode string    `json:"warehouse_code,omitempty"`
	WarehouseName string    `json:"warehouse_name,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// StockLine is one item's quantity at one location (with location + branch fields joined in).
type StockLine struct {
	LocationID    string    `json:"location_id"`
	LocationCode  string    `json:"location_code"`
	Zone          string    `json:"zone"`
	WarehouseCode string    `json:"warehouse_code"`
	WarehouseName string    `json:"warehouse_name"`
	Qty           int       `json:"qty"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type Transaction struct {
	ID           string    `json:"id"`
	ItemID       string    `json:"item_id"`
	ItemName     string    `json:"item_name,omitempty"`
	SKU          string    `json:"sku,omitempty"`
	LocationID    string    `json:"location_id"`
	LocationCode  string    `json:"location_code,omitempty"`
	WarehouseCode string    `json:"warehouse_code,omitempty"`
	WarehouseName string    `json:"warehouse_name,omitempty"`
	Type          string    `json:"type"` // RECEIVE | TRANSFER_IN | TRANSFER_OUT | ADJUST | ISSUE
	QtyChange     int       `json:"qty_change"`
	Note         string    `json:"note,omitempty"`
	User         string    `json:"user,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

type User struct {
	ID           string `json:"id"`
	Username     string `json:"username"`
	Role         string `json:"role"` // admin | staff
	PasswordHash string `json:"-"`
}

type Stats struct {
	TotalItems int `json:"total_items"`
	Categories int `json:"categories"`
	Locations  int `json:"locations"`
	LowStock   int `json:"low_stock"`
}

// ---- request DTOs ----

type ItemInput struct {
	SKU      string `json:"sku"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Unit     string `json:"unit"`
	MinStock int    `json:"min_stock"`
}

type LocationInput struct {
	Code        string `json:"code"`
	Zone        string `json:"zone"`
	Type        string `json:"type"`
	WarehouseID string `json:"warehouse_id"`
}

type WarehouseInput struct {
	Code string `json:"code"`
	Name string `json:"name"`
	City string `json:"city"`
}

type ReceiveInput struct {
	ItemID     string `json:"item_id"`
	LocationID string `json:"location_id"`
	Qty        int    `json:"qty"`
	Note       string `json:"note"`
}

type TransferInput struct {
	ItemID         string `json:"item_id"`
	FromLocationID string `json:"from_location_id"`
	ToLocationID   string `json:"to_location_id"`
	Qty            int    `json:"qty"`
	Note           string `json:"note"`
}

type AdjustInput struct {
	ItemID     string `json:"item_id"`
	LocationID string `json:"location_id"`
	NewQty     int    `json:"new_qty"`
	Note       string `json:"note"`
}

type LoginInput struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Request is a requisition: restock (INBOUND), goods issue (OUTBOUND), or new-item proposal (NEW_ITEM).
type Request struct {
	ID           string     `json:"id"`
	Type         string     `json:"type"`   // INBOUND | OUTBOUND | NEW_ITEM
	Status       string     `json:"status"` // PENDING | APPROVED | REJECTED
	ItemID       string     `json:"item_id,omitempty"`
	ItemName      string     `json:"item_name,omitempty"`
	LocationID    string     `json:"location_id,omitempty"`
	LocationCode  string     `json:"location_code,omitempty"`
	WarehouseCode string     `json:"warehouse_code,omitempty"`
	WarehouseName string     `json:"warehouse_name,omitempty"`
	Qty           int        `json:"qty"`
	SKU          string     `json:"sku,omitempty"`
	Category     string     `json:"category,omitempty"`
	Unit         string     `json:"unit,omitempty"`
	Note         string     `json:"note,omitempty"`
	RequestedBy  string     `json:"requested_by"`
	ReviewedBy   string     `json:"reviewed_by,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	ReviewedAt   *time.Time `json:"reviewed_at,omitempty"`
}

type RequestInput struct {
	Type       string `json:"type"`
	ItemID     string `json:"item_id"`
	LocationID string `json:"location_id"`
	Qty        int    `json:"qty"`
	// NEW_ITEM proposal
	SKU      string `json:"sku"`
	ItemName string `json:"item_name"`
	Category string `json:"category"`
	Unit     string `json:"unit"`
	Note     string `json:"note"`
}

type IssueInput struct {
	ItemID     string `json:"item_id"`
	LocationID string `json:"location_id"`
	Qty        int    `json:"qty"`
	Note       string `json:"note"`
}

// ItemFilter carries list query parameters.
type ItemFilter struct {
	Category string
	Search   string
	Sort     string
	LowStock bool
	Page     int
	Limit    int
}
