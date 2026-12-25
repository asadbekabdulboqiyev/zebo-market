BEGIN;
CREATE TABLE IF NOT EXISTS orders (
  id BIGSERIAL PRIMARY KEY,
  phone_id BIGINT NOT NULL REFERENCES phones(id) ON DELETE CASCADE,
  shop_id BIGINT NOT NULL REFERENCES shops(id) ON DELETE CASCADE,
  buyer_user_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
  buyer_name TEXT,
  buyer_phone TEXT,
  buyer_tg_id BIGINT,
  note TEXT,
  status TEXT NOT NULL DEFAULT 'NEW',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_orders_shop ON orders(shop_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_orders_phone ON orders(phone_id);
COMMIT;
