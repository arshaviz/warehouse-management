-- Demo seed. Idempotent: ON CONFLICT DO NOTHING / guarded inserts so re-running is safe.
-- Users are seeded separately in Go (bcrypt hashing).

INSERT INTO locations (code, zone, type) VALUES
    ('A1-R03', 'Zona A', 'Storage'),
    ('A2-R01', 'Zona A', 'Receiving'),
    ('B1-R05', 'Zona B', 'Storage'),
    ('C3-R02', 'Zona C', 'Picking')
ON CONFLICT (code) DO NOTHING;

INSERT INTO items (sku, name, category, unit, min_stock) VALUES
    ('SKU-BLD-0111', 'Semen Tiga Roda 50kg',  'Bahan Bangunan', 'Sak',    50),
    ('SKU-BLD-0142', 'Besi Beton 12mm',       'Bahan Bangunan', 'Batang', 100),
    ('SKU-PNT-0203', 'Cat Avitex 5kg',        'Cat',            'Kaleng', 15),
    ('SKU-PLB-0087', 'Pipa PVC 4 inch',       'Plumbing',       'Batang', 20),
    ('SKU-ELC-0142', 'Kabel NYM 2x1.5',       'Elektrikal',     'Roll',   10),
    ('SKU-TIL-0330', 'Keramik Roman 40x40',   'Keramik',        'Dus',    30),
    ('SKU-BLD-0155', 'Bata Merah',            'Bahan Bangunan', 'Buah',   500),
    ('SKU-BLD-0160', 'Pasir Beton',           'Bahan Bangunan', 'm3',     5),
    ('SKU-PNT-0210', 'Cat Dulux 20kg',        'Cat',            'Kaleng', 8),
    ('SKU-PLB-0090', 'Keran Air Onda',        'Plumbing',       'Buah',   12),
    ('SKU-ELC-0150', 'Saklar Broco',          'Elektrikal',     'Buah',   40),
    ('SKU-ELC-0155', 'MCB Schneider 10A',     'Elektrikal',     'Buah',   25),
    ('SKU-TIL-0335', 'Granit Garuda 60x60',   'Keramik',        'Dus',    20),
    ('SKU-TOO-0401', 'Bor Bosch GSB',         'Peralatan',      'Unit',   5),
    ('SKU-TOO-0405', 'Gerinda Makita',        'Peralatan',      'Unit',   5)
ON CONFLICT (sku) WHERE deleted_at IS NULL DO NOTHING;

INSERT INTO stock (item_id, location_id, qty)
SELECT i.id, l.id, v.qty
FROM (VALUES
    ('SKU-BLD-0111', 'A1-R03', 200),
    ('SKU-BLD-0111', 'B1-R05', 120),
    ('SKU-BLD-0142', 'A2-R01', 300),
    ('SKU-BLD-0142', 'B1-R05', 240),
    ('SKU-PNT-0203', 'A1-R03', 2),
    ('SKU-PNT-0203', 'B1-R05', 1),
    ('SKU-PLB-0087', 'B1-R05', 8),
    ('SKU-ELC-0142', 'A1-R03', 0),
    ('SKU-TIL-0330', 'C3-R02', 210),
    ('SKU-BLD-0155', 'C3-R02', 12000),
    ('SKU-BLD-0160', 'A2-R01', 3),
    ('SKU-PNT-0210', 'B1-R05', 40),
    ('SKU-PLB-0090', 'A1-R03', 80),
    ('SKU-ELC-0150', 'A1-R03', 150),
    ('SKU-ELC-0155', 'A1-R03', 60),
    ('SKU-TIL-0335', 'C3-R02', 15),
    ('SKU-TOO-0401', 'A2-R01', 8),
    ('SKU-TOO-0405', 'A2-R01', 2)
) AS v(sku, code, qty)
JOIN items i ON i.sku = v.sku AND i.deleted_at IS NULL
JOIN locations l ON l.code = v.code
ON CONFLICT (item_id, location_id) DO NOTHING;

-- Sample audit entries (only if none exist yet).
INSERT INTO stock_transactions (item_id, location_id, type, qty_change, note, username)
SELECT i.id, l.id, v.type, v.qty_change, '', v.username
FROM (VALUES
    ('SKU-BLD-0111', 'A1-R03', 'RECEIVE', 200, 'Budi Santoso'),
    ('SKU-BLD-0142', 'B1-R05', 'TRANSFER_IN', 60, 'Sari Dewi'),
    ('SKU-PNT-0203', 'B1-R05', 'ADJUST', -5, 'Budi Santoso'),
    ('SKU-TIL-0330', 'C3-R02', 'RECEIVE', 150, 'Sari Dewi'),
    ('SKU-ELC-0142', 'A1-R03', 'ADJUST', -12, 'Budi Santoso')
) AS v(sku, code, type, qty_change, username)
JOIN items i ON i.sku = v.sku AND i.deleted_at IS NULL
JOIN locations l ON l.code = v.code
WHERE NOT EXISTS (SELECT 1 FROM stock_transactions);
