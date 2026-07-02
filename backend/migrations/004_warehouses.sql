-- Multi-branch: a warehouse (branch) owns many locations. Stock/movements roll up per branch via location.

CREATE TABLE IF NOT EXISTS warehouses (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    code       text NOT NULL UNIQUE,
    name       text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE locations ADD COLUMN IF NOT EXISTS warehouse_id uuid REFERENCES warehouses(id);

INSERT INTO warehouses (code, name) VALUES
    ('JKT', 'Gudang Pusat Jakarta'),
    ('SBY', 'Cabang Surabaya')
ON CONFLICT (code) DO NOTHING;

-- Assign existing seed locations to branches (only if not yet assigned).
UPDATE locations l SET warehouse_id = w.id
FROM warehouses w
WHERE l.warehouse_id IS NULL AND (
    (w.code = 'JKT' AND l.code IN ('A1-R03', 'A2-R01')) OR
    (w.code = 'SBY' AND l.code IN ('B1-R05', 'C3-R02'))
);
