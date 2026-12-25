-- Zebo-Market: Production PostgreSQL schema
-- PostgreSQL 16+, extensions: pg_trgm, btree_gin

BEGIN;

CREATE EXTENSION IF NOT EXISTS pg_trgm;
CREATE EXTENSION IF NOT EXISTS btree_gin;
CREATE EXTENSION IF NOT EXISTS pgcrypto; -- for gen_random_uuid()

-- =========================
-- ENUMS
-- =========================
DO $$ BEGIN
    CREATE TYPE subscription_tier AS ENUM ('FREE', 'START', 'PRO');
EXCEPTION WHEN duplicate_object THEN NULL; END $$;

DO $$ BEGIN
    CREATE TYPE phone_condition AS ENUM ('NEW', 'USED');
EXCEPTION WHEN duplicate_object THEN NULL; END $$;

DO $$ BEGIN
    CREATE TYPE listing_status AS ENUM ('ACTIVE', 'SOLD', 'HIDDEN', 'DELETED');
EXCEPTION WHEN duplicate_object THEN NULL; END $$;

DO $$ BEGIN
    CREATE TYPE payment_provider AS ENUM ('PAYME', 'CLICK');
EXCEPTION WHEN duplicate_object THEN NULL; END $$;

DO $$ BEGIN
    CREATE TYPE payment_purpose AS ENUM ('SUBSCRIPTION_START', 'SUBSCRIPTION_PRO', 'VIP_BOOST');
EXCEPTION WHEN duplicate_object THEN NULL; END $$;

DO $$ BEGIN
    CREATE TYPE payment_status AS ENUM ('PENDING', 'PROCESSING', 'COMPLETED', 'CANCELLED', 'FAILED');
EXCEPTION WHEN duplicate_object THEN NULL; END $$;

DO $$ BEGIN
    CREATE TYPE request_status AS ENUM ('OPEN', 'FULFILLED', 'CANCELLED', 'EXPIRED');
EXCEPTION WHEN duplicate_object THEN NULL; END $$;

DO $$ BEGIN
    CREATE TYPE offer_status AS ENUM ('SENT', 'ACCEPTED', 'REJECTED', 'EXPIRED');
EXCEPTION WHEN duplicate_object THEN NULL; END $$;

-- =========================
-- MALLS (multi-tenant)
-- =========================
CREATE TABLE IF NOT EXISTS malls (
    id              BIGSERIAL PRIMARY KEY,
    slug            TEXT NOT NULL UNIQUE, -- e.g. 'zebo-jizzakh'
    name            TEXT NOT NULL,
    city            TEXT NOT NULL,
    address         TEXT,
    timezone        TEXT NOT NULL DEFAULT 'Asia/Tashkent',
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- =========================
-- USERS (buyers & sellers, Telegram identity)
-- =========================
CREATE TABLE IF NOT EXISTS users (
    id                  BIGSERIAL PRIMARY KEY,
    telegram_id         BIGINT NOT NULL UNIQUE,
    username            TEXT,
    first_name          TEXT,
    last_name           TEXT,
    phone_number        TEXT,
    language_code       TEXT DEFAULT 'uz',
    is_banned           BOOLEAN NOT NULL DEFAULT FALSE,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_users_username ON users (username) WHERE username IS NOT NULL;

-- =========================
-- SHOPS
-- =========================
CREATE TABLE IF NOT EXISTS shops (
    id                      BIGSERIAL PRIMARY KEY,
    mall_id                 BIGINT NOT NULL REFERENCES malls(id) ON DELETE RESTRICT,
    owner_user_id           BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    shop_name               TEXT NOT NULL,
    floor                   TEXT,
    shop_number             TEXT NOT NULL,
    phone_number            TEXT,
    telegram_channel_id     BIGINT, -- connected channel id (negative for channels)
    telegram_channel_title  TEXT,
    subscription_tier       subscription_tier NOT NULL DEFAULT 'FREE',
    subscription_expires_at TIMESTAMPTZ,
    is_verified             BOOLEAN NOT NULL DEFAULT FALSE,
    rating_avg              NUMERIC(3,2) NOT NULL DEFAULT 0,
    rating_count            INT NOT NULL DEFAULT 0,
    free_listing_limit      INT NOT NULL DEFAULT 3,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_shop_mall_number UNIQUE (mall_id, shop_number)
);
CREATE INDEX IF NOT EXISTS idx_shops_mall ON shops (mall_id);
CREATE INDEX IF NOT EXISTS idx_shops_owner ON shops (owner_user_id);
CREATE INDEX IF NOT EXISTS idx_shops_channel ON shops (telegram_channel_id) WHERE telegram_channel_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_shops_sub_expires ON shops (subscription_expires_at) WHERE subscription_tier <> 'FREE';

-- =========================
-- PHONES / LISTINGS
-- =========================
CREATE TABLE IF NOT EXISTS phones (
    id                  BIGSERIAL PRIMARY KEY,
    shop_id             BIGINT NOT NULL REFERENCES shops(id) ON DELETE CASCADE,
    mall_id             BIGINT NOT NULL REFERENCES malls(id) ON DELETE RESTRICT,
    -- source tracking
    source_channel_id   BIGINT,
    source_message_id   BIGINT,
    raw_text            TEXT,
    -- normalized fields
    brand               TEXT NOT NULL,
    model               TEXT NOT NULL,
    model_canonical     TEXT NOT NULL, -- normalized for search (e.g. "apple iphone 14 pro")
    storage_gb          INT,
    ram_gb              INT,
    condition           phone_condition NOT NULL DEFAULT 'USED',
    battery_health      SMALLINT, -- 0-100, nullable for non-iPhone/unknown
    has_box_docs        BOOLEAN NOT NULL DEFAULT FALSE,
    imei_registered     BOOLEAN, -- null unknown, true/false
    warranty_info       TEXT,
    color               TEXT,
    -- pricing
    price_usd           NUMERIC(12,2),
    price_uzs           NUMERIC(14,2),
    exchange_rate_used  NUMERIC(12,2),
    -- status & promotion
    status              listing_status NOT NULL DEFAULT 'ACTIVE',
    vip_until           TIMESTAMPTZ,
    -- media
    image_file_ids      TEXT[] NOT NULL DEFAULT '{}', -- Telegram file_ids
    -- metrics
    view_count          INT NOT NULL DEFAULT 0,
    contact_click_count INT NOT NULL DEFAULT 0,
    posted_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    sold_at             TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_battery_range CHECK (battery_health IS NULL OR (battery_health >= 0 AND battery_health <= 100)),
    CONSTRAINT chk_price_positive CHECK ((price_usd IS NULL OR price_usd > 0) AND (price_uzs IS NULL OR price_uzs > 0))
);

-- Uniqueness for channel-sourced posts (one message -> one listing)
CREATE UNIQUE INDEX IF NOT EXISTS uq_phones_channel_msg
    ON phones (source_channel_id, source_message_id)
    WHERE source_channel_id IS NOT NULL AND source_message_id IS NOT NULL;

-- Search indexes
CREATE INDEX IF NOT EXISTS idx_phones_active_vip_posted
    ON phones (status, vip_until DESC NULLS LAST, posted_at DESC)
    WHERE status = 'ACTIVE';
CREATE INDEX IF NOT EXISTS idx_phones_shop ON phones (shop_id);
CREATE INDEX IF NOT EXISTS idx_phones_mall ON phones (mall_id);
CREATE INDEX IF NOT EXISTS idx_phones_brand ON phones (brand);
CREATE INDEX IF NOT EXISTS idx_phones_model ON phones (model);
CREATE INDEX IF NOT EXISTS idx_phones_price_uzs ON phones (price_uzs) WHERE status = 'ACTIVE';
CREATE INDEX IF NOT EXISTS idx_phones_condition ON phones (condition);
CREATE INDEX IF NOT EXISTS idx_phones_storage ON phones (storage_gb);

-- Full-text / trigram search indexes for typo-tolerant instant search
CREATE INDEX IF NOT EXISTS idx_phones_model_canonical_trgm
    ON phones USING GIN (model_canonical gin_trgm_ops);
CREATE INDEX IF NOT EXISTS idx_phones_brand_trgm
    ON phones USING GIN (brand gin_trgm_ops);
CREATE INDEX IF NOT EXISTS idx_phones_raw_text_trgm
    ON phones USING GIN (raw_text gin_trgm_ops);
-- Combined search vector (brand + model + canonical + raw)
ALTER TABLE phones ADD COLUMN IF NOT EXISTS search_text TEXT
    GENERATED ALWAYS AS (
        lower(coalesce(brand,'') || ' ' || coalesce(model,'') || ' ' || coalesce(model_canonical,'') || ' ' || coalesce(raw_text,''))
    ) STORED;
CREATE INDEX IF NOT EXISTS idx_phones_search_text_trgm ON phones USING GIN (search_text gin_trgm_ops);

-- =========================
-- BUYER REQUESTS (Reverse Auction / "Jonli So'rov")
-- =========================
CREATE TABLE IF NOT EXISTS buyer_requests (
    id              BIGSERIAL PRIMARY KEY,
    buyer_user_id   BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    mall_id         BIGINT REFERENCES malls(id) ON DELETE SET NULL, -- null = any mall
    brand           TEXT,
    model           TEXT,
    storage_gb      INT,
    condition       phone_condition,
    min_battery     SMALLINT,
    max_price_uzs   NUMERIC(14,2),
    budget_text     TEXT, -- original free-form
    notes           TEXT,
    status          request_status NOT NULL DEFAULT 'OPEN',
    expires_at      TIMESTAMPTZ NOT NULL DEFAULT (NOW() + INTERVAL '24 hours'),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_buyer_requests_status ON buyer_requests (status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_buyer_requests_buyer ON buyer_requests (buyer_user_id);

-- =========================
-- REQUEST OFFERS (seller responses)
-- =========================
CREATE TABLE IF NOT EXISTS request_offers (
    id              BIGSERIAL PRIMARY KEY,
    request_id      BIGINT NOT NULL REFERENCES buyer_requests(id) ON DELETE CASCADE,
    shop_id         BIGINT NOT NULL REFERENCES shops(id) ON DELETE CASCADE,
    seller_user_id  BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    phone_id        BIGINT REFERENCES phones(id) ON DELETE SET NULL, -- optional link to existing listing
    price_uzs       NUMERIC(14,2) NOT NULL,
    message         TEXT,
    status          offer_status NOT NULL DEFAULT 'SENT',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_offer_request_shop UNIQUE (request_id, shop_id)
);
CREATE INDEX IF NOT EXISTS idx_request_offers_request ON request_offers (request_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_request_offers_shop ON request_offers (shop_id);

-- =========================
-- REQUEST DISPATCH LOG (tiered delivery tracking)
-- =========================
CREATE TABLE IF NOT EXISTS request_dispatches (
    id              BIGSERIAL PRIMARY KEY,
    request_id      BIGINT NOT NULL REFERENCES buyer_requests(id) ON DELETE CASCADE,
    shop_id         BIGINT NOT NULL REFERENCES shops(id) ON DELETE CASCADE,
    tier_at_send    subscription_tier NOT NULL,
    scheduled_at    TIMESTAMPTZ NOT NULL,
    sent_at         TIMESTAMPTZ,
    telegram_message_id BIGINT,
    error           TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_dispatch_request_shop UNIQUE (request_id, shop_id)
);
CREATE INDEX IF NOT EXISTS idx_dispatch_due ON request_dispatches (scheduled_at) WHERE sent_at IS NULL;

-- =========================
-- PAYMENTS (double-entry ledger friendly)
-- =========================
CREATE TABLE IF NOT EXISTS payments (
    id                  BIGSERIAL PRIMARY KEY,
    provider            payment_provider NOT NULL,
    provider_tx_id      TEXT, -- transaction id from provider (e.g. payme id)
    idempotency_key     TEXT NOT NULL,
    shop_id             BIGINT NOT NULL REFERENCES shops(id) ON DELETE RESTRICT,
    user_id             BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    purpose             payment_purpose NOT NULL,
    phone_id            BIGINT REFERENCES phones(id) ON DELETE SET NULL, -- for VIP_BOOST
    amount_tiyin        BIGINT NOT NULL, -- 1 UZS = 100 tiyin (Payme uses tiyin)
    amount_uzs          NUMERIC(14,2) NOT NULL GENERATED ALWAYS AS (amount_tiyin / 100.0) STORED,
    currency            TEXT NOT NULL DEFAULT 'UZS',
    status              payment_status NOT NULL DEFAULT 'PENDING',
    state_version       INT NOT NULL DEFAULT 0, -- optimistic concurrency
    provider_payload    JSONB NOT NULL DEFAULT '{}'::jsonb,
    error_message       TEXT,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at        TIMESTAMPTZ,
    cancelled_at        TIMESTAMPTZ,
    CONSTRAINT uq_payment_idempotency UNIQUE (provider, idempotency_key),
    CONSTRAINT chk_amount_positive CHECK (amount_tiyin > 0)
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_payments_provider_tx
    ON payments (provider, provider_tx_id)
    WHERE provider_tx_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_payments_shop ON payments (shop_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_payments_status ON payments (status);

-- =========================
-- LEDGER ENTRIES (double-entry)
-- =========================
CREATE TABLE IF NOT EXISTS ledger_entries (
    id              BIGSERIAL PRIMARY KEY,
    payment_id      BIGINT REFERENCES payments(id) ON DELETE RESTRICT,
    entry_date      DATE NOT NULL DEFAULT CURRENT_DATE,
    debit_account   TEXT NOT NULL,   -- e.g. 'cash_payme'
    credit_account  TEXT NOT NULL,   -- e.g. 'revenue_subscription'
    amount_tiyin    BIGINT NOT NULL CHECK (amount_tiyin > 0),
    currency        TEXT NOT NULL DEFAULT 'UZS',
    memo            TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_ledger_payment ON ledger_entries (payment_id);
CREATE INDEX IF NOT EXISTS idx_ledger_date ON ledger_entries (entry_date);

-- =========================
-- SUBSCRIPTION HISTORY
-- =========================
CREATE TABLE IF NOT EXISTS subscription_history (
    id              BIGSERIAL PRIMARY KEY,
    shop_id         BIGINT NOT NULL REFERENCES shops(id) ON DELETE CASCADE,
    payment_id      BIGINT REFERENCES payments(id) ON DELETE SET NULL,
    tier            subscription_tier NOT NULL,
    period_start    TIMESTAMPTZ NOT NULL,
    period_end      TIMESTAMPTZ NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_sub_history_shop ON subscription_history (shop_id, period_end DESC);

-- =========================
-- AUDIT LOGS
-- =========================
CREATE TABLE IF NOT EXISTS audit_logs (
    id              BIGSERIAL PRIMARY KEY,
    actor_user_id   BIGINT REFERENCES users(id) ON DELETE SET NULL,
    shop_id         BIGINT REFERENCES shops(id) ON DELETE SET NULL,
    action          TEXT NOT NULL, -- e.g. 'PHONE_CREATED', 'PHONE_SOLD', 'PAYMENT_COMPLETED'
    entity_type     TEXT NOT NULL,
    entity_id       BIGINT,
    meta            JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_audit_entity ON audit_logs (entity_type, entity_id);
CREATE INDEX IF NOT EXISTS idx_audit_created ON audit_logs (created_at DESC);

-- =========================
-- SEARCH LOGS (analytics)
-- =========================
CREATE TABLE IF NOT EXISTS search_logs (
    id              BIGSERIAL PRIMARY KEY,
    user_id         BIGINT REFERENCES users(id) ON DELETE SET NULL,
    query           TEXT,
    filters         JSONB NOT NULL DEFAULT '{}'::jsonb,
    results_count   INT NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_search_logs_created ON search_logs (created_at DESC);
CREATE INDEX IF NOT EXISTS idx_search_logs_query_trgm ON search_logs USING GIN (lower(query) gin_trgm_ops);

-- =========================
-- APP SETTINGS (exchange rate etc.)
-- =========================
CREATE TABLE IF NOT EXISTS app_settings (
    key         TEXT PRIMARY KEY,
    value       TEXT NOT NULL,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO app_settings (key, value) VALUES
    ('usd_uzs_rate', '12600'),
    ('vip_boost_price_uzs', '10000'),
    ('vip_boost_hours', '24'),
    ('sub_start_price_uzs', '99000'),
    ('sub_pro_price_uzs', '199000'),
    ('free_listing_limit', '3')
ON CONFLICT (key) DO NOTHING;

-- =========================
-- SEED MALLS
-- =========================
INSERT INTO malls (slug, name, city, address) VALUES
    ('zebo-jizzakh', 'Zebo Savdo Markazi', 'Jizzax', 'Jizzax shahri, Zebo savdo markazi'),
    ('malika-tashkent', 'Malika Savdo Markazi', 'Toshkent', 'Toshkent shahri, Malika savdo markazi')
ON CONFLICT (slug) DO NOTHING;

-- =========================
-- UPDATED_AT trigger helper
-- =========================
CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DO $$ DECLARE t TEXT; BEGIN
    FOREACH t IN ARRAY ARRAY['malls','users','shops','phones','buyer_requests','payments'] LOOP
        EXECUTE format('DROP TRIGGER IF EXISTS trg_%I_updated_at ON %I; CREATE TRIGGER trg_%I_updated_at BEFORE UPDATE ON %I FOR EACH ROW EXECUTE FUNCTION set_updated_at();', t, t, t, t);
    END LOOP;
END $$;

COMMIT;
