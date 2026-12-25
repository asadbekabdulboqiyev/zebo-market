CREATE TABLE IF NOT EXISTS images (
  id BIGSERIAL PRIMARY KEY,
  owner_tg_id BIGINT,
  filename TEXT,
  content_type TEXT,
  data BYTEA NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_images_owner ON images(owner_tg_id, created_at DESC);
