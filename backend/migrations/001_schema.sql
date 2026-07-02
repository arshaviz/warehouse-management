-- Schema for warehouse item management. Idempotent (IF NOT EXISTS) so it can run on every startup.

CREATE TABLE IF NOT EXISTS items (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    sku        text NOT NULL,
    name       text NOT NULL,
    category   text NOT NULL,
    unit       text NOT NULL,
    min_stock  int  NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);
-- Partial unique index: SKU unique among active items, reusable after soft delete.
CREATE UNIQUE INDEX IF NOT EXISTS items_sku_active_uk ON items (sku) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS locations (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    code       text NOT NULL UNIQUE,
    zone       text NOT NULL,
    type       text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS stock (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    item_id     uuid NOT NULL REFERENCES items(id),
    location_id uuid NOT NULL REFERENCES locations(id),
    qty         int  NOT NULL DEFAULT 0 CHECK (qty >= 0),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (item_id, location_id)
);

CREATE TABLE IF NOT EXISTS stock_transactions (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    item_id     uuid NOT NULL REFERENCES items(id),
    location_id uuid NOT NULL REFERENCES locations(id),
    type        text NOT NULL,           -- RECEIVE | TRANSFER_IN | TRANSFER_OUT | ADJUST
    qty_change  int  NOT NULL,
    note        text NOT NULL DEFAULT '',
    username    text NOT NULL DEFAULT '',
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS stock_tx_item_idx ON stock_transactions (item_id, created_at DESC);

CREATE TABLE IF NOT EXISTS users (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    username      text NOT NULL UNIQUE,
    password_hash text NOT NULL,
    role          text NOT NULL,          -- admin | staff
    created_at    timestamptz NOT NULL DEFAULT now()
);
