-- A city can hold several warehouses. City is just an attribute of a warehouse
-- (no operations of its own), so a text column is enough — no separate entity.

ALTER TABLE warehouses ADD COLUMN IF NOT EXISTS city text NOT NULL DEFAULT '';

UPDATE warehouses SET city = 'Jakarta'  WHERE code = 'JKT' AND city = '';
UPDATE warehouses SET city = 'Surabaya' WHERE code = 'SBY' AND city = '';
