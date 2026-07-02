-- Requisition workflow: staff submits a request, admin approves/rejects.
-- INBOUND (restock existing), OUTBOUND (goods issue), NEW_ITEM (propose a new master item).

CREATE TABLE IF NOT EXISTS requests (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    type         text NOT NULL,                  -- INBOUND | OUTBOUND | NEW_ITEM
    status       text NOT NULL DEFAULT 'PENDING',-- PENDING | APPROVED | REJECTED
    item_id      uuid REFERENCES items(id),      -- null for NEW_ITEM
    location_id  uuid REFERENCES locations(id),  -- null for NEW_ITEM
    qty          int  NOT NULL DEFAULT 0,
    -- proposed master data (NEW_ITEM only)
    sku          text NOT NULL DEFAULT '',
    item_name    text NOT NULL DEFAULT '',
    category     text NOT NULL DEFAULT '',
    unit         text NOT NULL DEFAULT '',
    note         text NOT NULL DEFAULT '',
    requested_by text NOT NULL DEFAULT '',
    reviewed_by  text NOT NULL DEFAULT '',
    created_at   timestamptz NOT NULL DEFAULT now(),
    reviewed_at  timestamptz
);
CREATE INDEX IF NOT EXISTS requests_status_idx ON requests (status, created_at DESC);
