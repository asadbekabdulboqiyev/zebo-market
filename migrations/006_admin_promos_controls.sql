BEGIN;

ALTER TABLE shops ADD COLUMN IF NOT EXISTS is_blocked BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE shops ADD COLUMN IF NOT EXISTS is_featured BOOLEAN NOT NULL DEFAULT FALSE;

ALTER TABLE phones ADD COLUMN IF NOT EXISTS is_featured BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE phones ADD COLUMN IF NOT EXISTS discount_percent INT;
ALTER TABLE phones ADD COLUMN IF NOT EXISTS old_price_usd NUMERIC(10,2);

CREATE TABLE IF NOT EXISTS promotions (
  id BIGSERIAL PRIMARY KEY,
  shop_id BIGINT REFERENCES shops(id) ON DELETE CASCADE,
  title TEXT NOT NULL,
  subtitle TEXT,
  discount_percent INT,
  is_active BOOLEAN NOT NULL DEFAULT TRUE,
  starts_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  ends_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_promotions_active ON promotions(is_active, created_at DESC);

CREATE TABLE IF NOT EXISTS site_settings (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO site_settings(key,value) VALUES
  ('banner_text', 'Zebo Market — Jizzaxdagi eng yaxshi telefon narxlari bir joyda!'),
  ('ticker_enabled', '1')
ON CONFLICT (key) DO NOTHING;

COMMIT;
