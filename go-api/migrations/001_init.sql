CREATE TABLE IF NOT EXISTS products (
    id             BIGSERIAL PRIMARY KEY,
    name           TEXT        NOT NULL,
    description    TEXT,
    starting_bid   BIGINT      NOT NULL CHECK (starting_bid >= 0),
    min_bid_amount BIGINT      NOT NULL CHECK (min_bid_amount > 0),
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS bids (
    id          BIGSERIAL PRIMARY KEY,
    product_id  BIGINT      NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    bidder_name TEXT        NOT NULL,
    amount      BIGINT      NOT NULL CHECK (amount > 0),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_bids_product_created ON bids (product_id, created_at DESC);

-- Seed data (only inserted into an empty database)
INSERT INTO products (id, name, description, starting_bid, min_bid_amount, created_at)
SELECT * FROM (VALUES
    (1, 'Vintage Rolex Submariner 5513', '1968 reference 5513, matte dial, fully serviced in 2025. Box and papers included.', 150000000, 5000000, TIMESTAMPTZ '2026-12-01 09:00:00+07'),
    (2, 'Royal Enfield Classic 350 (1972)', 'Restored classic motorcycle, original engine, documents complete.', 45000000, 1000000, TIMESTAMPTZ '2026-12-01 10:00:00+07'),
    (3, 'Batik Tulis Lasem Antique Cloth', 'Hand-drawn batik from the 1930s, natural dyes, museum-grade condition.', 12000000, 500000, TIMESTAMPTZ '2026-12-02 08:30:00+07'),
    (4, 'Signed Gibson Les Paul Standard', '2019 Les Paul Standard signed by the band, certificate of authenticity.', 60000000, 2000000, TIMESTAMPTZ '2026-12-03 14:00:00+07')
) AS v
WHERE NOT EXISTS (SELECT 1 FROM products);

INSERT INTO bids (product_id, bidder_name, amount, created_at)
SELECT * FROM (VALUES
    (1, 'andi',   155000000, TIMESTAMPTZ '2026-12-02 11:00:00+07'),
    (1, 'budi',   160000000, TIMESTAMPTZ '2026-12-03 15:20:00+07'),
    (1, 'citra',  170000000, TIMESTAMPTZ '2026-12-04 20:45:00+07'),
    (2, 'dewi',    46000000, TIMESTAMPTZ '2026-12-02 13:10:00+07'),
    (2, 'andi',    48000000, TIMESTAMPTZ '2026-12-04 09:05:00+07'),
    (3, 'eko',     12500000, TIMESTAMPTZ '2026-12-03 10:00:00+07')
) AS v
WHERE NOT EXISTS (SELECT 1 FROM bids);

SELECT setval('products_id_seq', (SELECT COALESCE(MAX(id), 1) FROM products));
