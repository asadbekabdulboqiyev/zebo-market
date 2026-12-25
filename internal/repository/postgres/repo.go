package postgres

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zebo-market/zebo-market/internal/domain"
)

type Repo struct {
	Pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repo { return &Repo{Pool: pool} }

func (r *Repo) UpsertUser(ctx context.Context, tgID int64, username, firstName, lastName, lang string) (*domain.User, error) {
	q := `INSERT INTO users (telegram_id, username, first_name, last_name, language_code)
	      VALUES ($1,$2,$3,$4,$5)
	      ON CONFLICT (telegram_id) DO UPDATE SET
	        username=EXCLUDED.username, first_name=EXCLUDED.first_name, last_name=EXCLUDED.last_name,
	        language_code=COALESCE(NULLIF(EXCLUDED.language_code,''), users.language_code), updated_at=NOW()
	      RETURNING id, telegram_id, coalesce(username,''), coalesce(first_name,''), coalesce(last_name,''), coalesce(phone_number,''), coalesce(language_code,'uz'), is_banned, created_at`
	var u domain.User
	err := r.Pool.QueryRow(ctx, q, tgID, username, firstName, lastName, lang).Scan(
		&u.ID, &u.TelegramID, &u.Username, &u.FirstName, &u.LastName, &u.PhoneNumber, &u.LanguageCode, &u.IsBanned, &u.CreatedAt)
	return &u, err
}

func (r *Repo) GetUserByTelegramID(ctx context.Context, tgID int64) (*domain.User, error) {
	q := `SELECT id, telegram_id, coalesce(username,''), coalesce(first_name,''), coalesce(last_name,''), coalesce(phone_number,''), coalesce(language_code,'uz'), is_banned, created_at FROM users WHERE telegram_id=$1`
	var u domain.User
	err := r.Pool.QueryRow(ctx, q, tgID).Scan(&u.ID, &u.TelegramID, &u.Username, &u.FirstName, &u.LastName, &u.PhoneNumber, &u.LanguageCode, &u.IsBanned, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &u, err
}

func shopSelect() string {
	return `SELECT s.id, s.mall_id, s.owner_user_id, s.shop_name, coalesce(s.floor,''), s.shop_number, coalesce(s.phone_number,''),
			s.telegram_channel_id, coalesce(s.telegram_channel_title,''), s.subscription_tier, s.subscription_expires_at,
			s.is_verified, s.rating_avg, s.rating_count, s.free_listing_limit,
			coalesce(s.logo_url,''), coalesce(s.cover_url,''), coalesce(s.description,''), coalesce(s.working_hours,''), coalesce(s.map_url,''),
			s.is_blocked, s.is_featured,
			coalesce(m.name,''), coalesce(m.slug,''),
			COALESCE((SELECT COUNT(*) FROM phones p WHERE p.shop_id=s.id AND p.status='ACTIVE'),0) as active_listings,
			s.created_at
		FROM shops s
		JOIN malls m ON m.id=s.mall_id`
}

func (r *Repo) GetShopByChannelID(ctx context.Context, channelID int64) (*domain.Shop, error) {
	return scanShop(r.Pool.QueryRow(ctx, shopSelect()+` WHERE s.telegram_channel_id=$1`, channelID))
}

func (r *Repo) GetShopByOwner(ctx context.Context, ownerUserID int64) (*domain.Shop, error) {
	return scanShop(r.Pool.QueryRow(ctx, shopSelect()+` WHERE s.owner_user_id=$1 ORDER BY s.id DESC LIMIT 1`, ownerUserID))
}

func (r *Repo) GetShopByID(ctx context.Context, id int64) (*domain.Shop, error) {
	return scanShop(r.Pool.QueryRow(ctx, shopSelect()+` WHERE s.id=$1`, id))
}

func (r *Repo) ListShops(ctx context.Context, mallSlug string) ([]domain.Shop, error) {
	q := shopSelect() + ` WHERE m.is_active=TRUE AND s.is_blocked=FALSE`
	args := []any{}
	if mallSlug != "" {
		args = append(args, mallSlug)
		q += ` AND m.slug=$1`
	}
	q += ` ORDER BY s.is_verified DESC, active_listings DESC, s.rating_avg DESC, s.id ASC`
	rows, err := r.Pool.Query(ctx, q, args...)
	if err != nil { return nil, err }
	defer rows.Close()
	out := []domain.Shop{}
	for rows.Next() {
		sh, err := scanShopRow(rows)
		if err != nil { return nil, err }
		out = append(out, *sh)
	}
	return out, rows.Err()
}

func scanShop(row pgx.Row) (*domain.Shop, error) {
	var s domain.Shop
	err := row.Scan(&s.ID, &s.MallID, &s.OwnerUserID, &s.ShopName, &s.Floor, &s.ShopNumber, &s.PhoneNumber,
		&s.TelegramChannelID, &s.TelegramChannelTitle, &s.SubscriptionTier, &s.SubscriptionExpiresAt,
		&s.IsVerified, &s.RatingAvg, &s.RatingCount, &s.FreeListingLimit,
		&s.LogoURL, &s.CoverURL, &s.Description, &s.WorkingHours, &s.MapURL,
		&s.IsBlocked, &s.IsFeatured,
		&s.MallName, &s.MallSlug, &s.ActiveListings, &s.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) { return nil, nil }
	return &s, err
}

func scanShopRow(rows pgx.Rows) (*domain.Shop, error) {
	var s domain.Shop
	err := rows.Scan(&s.ID, &s.MallID, &s.OwnerUserID, &s.ShopName, &s.Floor, &s.ShopNumber, &s.PhoneNumber,
		&s.TelegramChannelID, &s.TelegramChannelTitle, &s.SubscriptionTier, &s.SubscriptionExpiresAt,
		&s.IsVerified, &s.RatingAvg, &s.RatingCount, &s.FreeListingLimit,
		&s.LogoURL, &s.CoverURL, &s.Description, &s.WorkingHours, &s.MapURL,
		&s.IsBlocked, &s.IsFeatured,
		&s.MallName, &s.MallSlug, &s.ActiveListings, &s.CreatedAt)
	return &s, err
}

func (r *Repo) ListMalls(ctx context.Context) ([]domain.Mall, error) {
	rows, err := r.Pool.Query(ctx, `SELECT id, slug, name, city, coalesce(address,''), timezone, is_active, created_at FROM malls WHERE is_active=TRUE ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Mall
	for rows.Next() {
		var m domain.Mall
		if err := rows.Scan(&m.ID, &m.Slug, &m.Name, &m.City, &m.Address, &m.Timezone, &m.IsActive, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *Repo) GetMallBySlug(ctx context.Context, slug string) (*domain.Mall, error) {
	var m domain.Mall
	err := r.Pool.QueryRow(ctx, `SELECT id, slug, name, city, coalesce(address,''), timezone, is_active, created_at FROM malls WHERE slug=$1`, slug).
		Scan(&m.ID, &m.Slug, &m.Name, &m.City, &m.Address, &m.Timezone, &m.IsActive, &m.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &m, err
}

type UpsertPhoneParams struct {
	ShopID          int64
	MallID          int64
	SourceChannelID *int64
	SourceMessageID *int64
	RawText         string
	Brand           string
	Model           string
	ModelCanonical  string
	StorageGB       *int
	RAMGB           *int
	Condition       domain.PhoneCondition
	BatteryHealth   *int
	HasBoxDocs      bool
	IMEIRegistered  *bool
	PriceUSD        *float64
	PriceUZS        *float64
	ExchangeRate    *float64
	ImageFileIDs    []string
	ImageURL        string
}

func (r *Repo) UpsertPhoneFromChannel(ctx context.Context, p UpsertPhoneParams) (*domain.Phone, error) {
	if p.ImageFileIDs == nil { p.ImageFileIDs = []string{} }
	q := `INSERT INTO phones (
			shop_id, mall_id, source_channel_id, source_message_id, raw_text,
			brand, model, model_canonical, storage_gb, ram_gb, condition, battery_health,
			has_box_docs, imei_registered, price_usd, price_uzs, exchange_rate_used, image_file_ids, image_url, status, posted_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,'ACTIVE',NOW())
		ON CONFLICT (source_channel_id, source_message_id) WHERE source_channel_id IS NOT NULL AND source_message_id IS NOT NULL
		DO UPDATE SET
			raw_text=EXCLUDED.raw_text, brand=EXCLUDED.brand, model=EXCLUDED.model, model_canonical=EXCLUDED.model_canonical,
			storage_gb=EXCLUDED.storage_gb, ram_gb=EXCLUDED.ram_gb, condition=EXCLUDED.condition, battery_health=EXCLUDED.battery_health,
			has_box_docs=EXCLUDED.has_box_docs, imei_registered=EXCLUDED.imei_registered,
			price_usd=EXCLUDED.price_usd, price_uzs=EXCLUDED.price_uzs, exchange_rate_used=EXCLUDED.exchange_rate_used,
			image_file_ids=CASE WHEN array_length(EXCLUDED.image_file_ids,1) > 0 THEN EXCLUDED.image_file_ids ELSE phones.image_file_ids END,
			image_url=CASE WHEN EXCLUDED.image_url <> '' THEN EXCLUDED.image_url ELSE phones.image_url END,
			status=CASE WHEN phones.status='SOLD' THEN phones.status ELSE 'ACTIVE' END,
			updated_at=NOW()
		RETURNING id`
	var id int64
	err := r.Pool.QueryRow(ctx, q,
		p.ShopID, p.MallID, p.SourceChannelID, p.SourceMessageID, p.RawText,
		p.Brand, p.Model, p.ModelCanonical, p.StorageGB, p.RAMGB, p.Condition, p.BatteryHealth,
		p.HasBoxDocs, p.IMEIRegistered, p.PriceUSD, p.PriceUZS, p.ExchangeRate, p.ImageFileIDs, p.ImageURL,
	).Scan(&id)
	if err != nil {
		return nil, err
	}
	return r.GetPhoneByID(ctx, id)
}

func (r *Repo) GetPhoneByID(ctx context.Context, id int64) (*domain.Phone, error) {
	q := basePhoneSelect() + ` WHERE p.id=$1`
	return scanPhone(r.Pool.QueryRow(ctx, q, id))
}

func basePhoneSelect() string {
	return `SELECT p.id, p.shop_id, p.mall_id, p.source_channel_id, p.source_message_id, coalesce(p.raw_text,''),
		p.brand, p.model, p.model_canonical, p.storage_gb, p.ram_gb, p.condition, p.battery_health,
		p.has_box_docs, p.imei_registered, coalesce(p.warranty_info,''), coalesce(p.color,''),
		p.price_usd, p.price_uzs, p.exchange_rate_used, p.status, p.vip_until,
		(p.vip_until IS NOT NULL AND p.vip_until > NOW()) as is_vip,
		p.image_file_ids, coalesce(p.image_url,''), p.view_count, p.posted_at, p.sold_at, p.created_at,
		s.shop_name, s.shop_number, coalesce(s.floor,''), m.name, m.slug,
		coalesce(s.phone_number,''), u.telegram_id, coalesce(u.username,''),
		coalesce(s.logo_url,''), coalesce(s.map_url,''), coalesce(s.description,''), coalesce(s.working_hours,'')
	FROM phones p
	JOIN shops s ON s.id = p.shop_id
	JOIN malls m ON m.id = p.mall_id
	JOIN users u ON u.id = s.owner_user_id`
}

func scanPhone(row pgx.Row) (*domain.Phone, error) {
	var p domain.Phone
	err := row.Scan(
		&p.ID, &p.ShopID, &p.MallID, &p.SourceChannelID, &p.SourceMessageID, &p.RawText,
		&p.Brand, &p.Model, &p.ModelCanonical, &p.StorageGB, &p.RAMGB, &p.Condition, &p.BatteryHealth,
		&p.HasBoxDocs, &p.IMEIRegistered, &p.WarrantyInfo, &p.Color,
		&p.PriceUSD, &p.PriceUZS, &p.ExchangeRateUsed, &p.Status, &p.VIPUntil,
		&p.IsVIP, &p.ImageFileIDs, &p.ImageURL, &p.ViewCount, &p.PostedAt, &p.SoldAt, &p.CreatedAt,
		&p.ShopName, &p.ShopNumber, &p.Floor, &p.MallName, &p.MallSlug,
		&p.ShopPhone, &p.OwnerTgID, &p.OwnerTgUser,
		&p.ShopLogoURL, &p.ShopMapURL, &p.ShopDescription, &p.ShopWorkingHours,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &p, err
}

func (r *Repo) SearchPhones(ctx context.Context, f domain.SearchFilter) ([]domain.Phone, int, error) {
	if f.Limit <= 0 || f.Limit > 100 {
		f.Limit = 20
	}
	if f.Offset < 0 {
		f.Offset = 0
	}
	args := []any{}
	where := []string{"p.status = 'ACTIVE'", "s.is_blocked = FALSE"}
	add := func(cond string, val any) {
		args = append(args, val)
		where = append(where, fmt.Sprintf(cond, len(args)))
	}

	if f.MallSlug != "" {
		add("m.slug = $%d", f.MallSlug)
	}
	if f.Brand != "" {
		add("lower(p.brand) = lower($%d)", f.Brand)
	}
	if f.Condition != "" {
		add("p.condition = $%d", f.Condition)
	}
	if f.StorageGB > 0 {
		add("p.storage_gb = $%d", f.StorageGB)
	}
	if f.MinPrice > 0 {
		add("p.price_uzs >= $%d", f.MinPrice)
	}
	if f.MaxPrice > 0 {
		add("p.price_uzs <= $%d", f.MaxPrice)
	}
	if f.MinBattery > 0 {
		add("p.battery_health >= $%d", f.MinBattery)
	}
	if f.Model != "" {
		// typo-tolerant: trigram similarity on model_canonical + ILIKE fallback
		args = append(args, strings.ToLower(f.Model))
		idx := len(args)
		where = append(where, fmt.Sprintf("(p.model_canonical ILIKE '%%' || $%d || '%%' OR similarity(p.model_canonical, $%d) > 0.2 OR p.search_text ILIKE '%%' || $%d || '%%')", idx, idx, idx))
	}
	if f.Query != "" {
		args = append(args, strings.ToLower(f.Query))
		idx := len(args)
		where = append(where, fmt.Sprintf("(p.search_text ILIKE '%%' || $%d || '%%' OR similarity(p.model_canonical, $%d) > 0.15 OR s.shop_name ILIKE '%%' || $%d || '%%')", idx, idx, idx))
	}

	order := " (p.vip_until IS NOT NULL AND p.vip_until > NOW()) DESC, p.posted_at DESC"
	switch f.Sort {
	case "cheapest":
		order = " (p.vip_until IS NOT NULL AND p.vip_until > NOW()) DESC, p.price_uzs ASC NULLS LAST, p.posted_at DESC"
	case "newest":
		order = " (p.vip_until IS NOT NULL AND p.vip_until > NOW()) DESC, p.posted_at DESC"
	case "vip":
		order = " (p.vip_until IS NOT NULL AND p.vip_until > NOW()) DESC, p.vip_until DESC NULLS LAST, p.posted_at DESC"
	}

	whereSQL := "WHERE " + strings.Join(where, " AND ")
	countQ := `SELECT COUNT(*) FROM phones p JOIN shops s ON s.id=p.shop_id JOIN malls m ON m.id=p.mall_id ` + whereSQL
	var total int
	if err := r.Pool.QueryRow(ctx, countQ, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	args = append(args, f.Limit, f.Offset)
	q := basePhoneSelect() + " " + whereSQL + " ORDER BY " + order + fmt.Sprintf(" LIMIT $%d OFFSET $%d", len(args)-1, len(args))
	rows, err := r.Pool.Query(ctx, q, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []domain.Phone{}
	for rows.Next() {
		var p domain.Phone
		err := rows.Scan(
			&p.ID, &p.ShopID, &p.MallID, &p.SourceChannelID, &p.SourceMessageID, &p.RawText,
			&p.Brand, &p.Model, &p.ModelCanonical, &p.StorageGB, &p.RAMGB, &p.Condition, &p.BatteryHealth,
			&p.HasBoxDocs, &p.IMEIRegistered, &p.WarrantyInfo, &p.Color,
			&p.PriceUSD, &p.PriceUZS, &p.ExchangeRateUsed, &p.Status, &p.VIPUntil,
			&p.IsVIP, &p.ImageFileIDs, &p.ImageURL, &p.ViewCount, &p.PostedAt, &p.SoldAt, &p.CreatedAt,
			&p.ShopName, &p.ShopNumber, &p.Floor, &p.MallName, &p.MallSlug,
			&p.ShopPhone, &p.OwnerTgID, &p.OwnerTgUser,
			&p.ShopLogoURL, &p.ShopMapURL, &p.ShopDescription, &p.ShopWorkingHours,
		)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, p)
	}
	return out, total, rows.Err()
}

func (r *Repo) LogSearch(ctx context.Context, userID *int64, query string, filtersJSON string, resultsCount int) error {
	_, err := r.Pool.Exec(ctx, `INSERT INTO search_logs (user_id, query, filters, results_count) VALUES ($1,$2,$3::jsonb,$4)`, userID, query, filtersJSON, resultsCount)
	return err
}

func (r *Repo) MarkPhoneSold(ctx context.Context, phoneID, shopID int64) error {
	ct, err := r.Pool.Exec(ctx, `UPDATE phones SET status='SOLD', sold_at=NOW(), updated_at=NOW() WHERE id=$1 AND shop_id=$2 AND status='ACTIVE'`, phoneID, shopID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return fmt.Errorf("phone not found or not active")
	}
	return nil
}

func (r *Repo) UpdatePhoneByOwner(ctx context.Context, phoneID, shopID int64, brand, model string, storageGB, ramGB, battery *int, condition string, hasBox bool, imei *bool, priceUSD float64, rate float64, imageURL string) error {
	var uzs *float64
	if priceUSD > 0 { v := priceUSD * rate; uzs = &v }
	_, err := r.Pool.Exec(ctx, `UPDATE phones SET brand=$3, model=$4, model_canonical=lower($4), storage_gb=$5, ram_gb=$6, battery_health=$7, condition=$8, has_box_docs=$9, imei_registered=$10, price_usd=$11, price_uzs=$12, exchange_rate_used=$13, image_url=CASE WHEN $14<>'' THEN $14 ELSE image_url END, updated_at=NOW() WHERE id=$1 AND shop_id=$2`,
		phoneID, shopID, brand, model, storageGB, ramGB, battery, condition, hasBox, imei, priceUSD, uzs, rate, imageURL)
	return err
}

func (r *Repo) UpdatePhonePrice(ctx context.Context, phoneID, shopID int64, priceUSD, priceUZS, rate float64) error {
	var usd, uzs *float64
	if priceUSD > 0 {
		usd = &priceUSD
	}
	if priceUZS > 0 {
		uzs = &priceUZS
	}
	ct, err := r.Pool.Exec(ctx, `UPDATE phones SET price_usd=COALESCE($3,price_usd), price_uzs=COALESCE($4,price_uzs), exchange_rate_used=$5, updated_at=NOW() WHERE id=$1 AND shop_id=$2`, phoneID, shopID, usd, uzs, rate)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return fmt.Errorf("phone not found")
	}
	return nil
}

func (r *Repo) ListShopPhones(ctx context.Context, shopID int64, limit int) ([]domain.Phone, error) {
	if limit <= 0 {
		limit = 50
	}
	q := basePhoneSelect() + ` WHERE p.shop_id=$1 AND p.status IN ('ACTIVE','HIDDEN') ORDER BY p.posted_at DESC LIMIT $2`
	rows, err := r.Pool.Query(ctx, q, shopID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Phone
	for rows.Next() {
		ph, err := scanPhone(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *ph)
	}
	return out, rows.Err()
}

func (r *Repo) CreatePayment(ctx context.Context, p domain.Payment) (int64, error) {
	q := `INSERT INTO payments (provider, provider_tx_id, idempotency_key, shop_id, user_id, purpose, phone_id, amount_tiyin, status, provider_payload)
	      VALUES ($1,NULLIF($2,''),$3,$4,$5,$6,$7,$8,$9,'{}'::jsonb)
	      ON CONFLICT (provider, idempotency_key) DO UPDATE SET updated_at=NOW()
	      RETURNING id`
	var id int64
	err := r.Pool.QueryRow(ctx, q, p.Provider, p.ProviderTxID, p.IdempotencyKey, p.ShopID, p.UserID, p.Purpose, p.PhoneID, p.AmountTiyin, p.Status).Scan(&id)
	return id, err
}

func (r *Repo) GetPaymentByProviderTx(ctx context.Context, provider domain.PaymentProvider, txID string) (*domain.Payment, error) {
	q := `SELECT id, provider, coalesce(provider_tx_id,''), idempotency_key, shop_id, user_id, purpose, phone_id, amount_tiyin, status, created_at FROM payments WHERE provider=$1 AND provider_tx_id=$2`
	var p domain.Payment
	err := r.Pool.QueryRow(ctx, q, provider, txID).Scan(&p.ID, &p.Provider, &p.ProviderTxID, &p.IdempotencyKey, &p.ShopID, &p.UserID, &p.Purpose, &p.PhoneID, &p.AmountTiyin, &p.Status, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &p, err
}

func (r *Repo) GetPaymentByID(ctx context.Context, id int64) (*domain.Payment, error) {
	q := `SELECT id, provider, coalesce(provider_tx_id,''), idempotency_key, shop_id, user_id, purpose, phone_id, amount_tiyin, status, created_at FROM payments WHERE id=$1`
	var p domain.Payment
	err := r.Pool.QueryRow(ctx, q, id).Scan(&p.ID, &p.Provider, &p.ProviderTxID, &p.IdempotencyKey, &p.ShopID, &p.UserID, &p.Purpose, &p.PhoneID, &p.AmountTiyin, &p.Status, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &p, err
}

func (r *Repo) SetPaymentProviderTxID(ctx context.Context, paymentID int64, providerTxID string) error {
	_, err := r.Pool.Exec(ctx, `UPDATE payments SET provider_tx_id=$2, updated_at=NOW() WHERE id=$1`, paymentID, providerTxID)
	return err
}

// CompletePayment atomically marks payment completed and applies the business effect.
func (r *Repo) CompletePayment(ctx context.Context, provider domain.PaymentProvider, providerTxID string) (*domain.Payment, error) {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var p domain.Payment
	err = tx.QueryRow(ctx, `SELECT id, provider, coalesce(provider_tx_id,''), idempotency_key, shop_id, user_id, purpose, phone_id, amount_tiyin, status, created_at
		FROM payments WHERE provider=$1 AND provider_tx_id=$2 FOR UPDATE`, provider, providerTxID).
		Scan(&p.ID, &p.Provider, &p.ProviderTxID, &p.IdempotencyKey, &p.ShopID, &p.UserID, &p.Purpose, &p.PhoneID, &p.AmountTiyin, &p.Status, &p.CreatedAt)
	if err != nil {
		return nil, err
	}
	if p.Status == domain.PaymentCompleted {
		if err := tx.Commit(ctx); err != nil {
			return nil, err
		}
		return &p, nil
	}
	if p.Status != domain.PaymentPending && p.Status != domain.PaymentProcessing {
		return nil, fmt.Errorf("payment in invalid state: %s", p.Status)
	}

	_, err = tx.Exec(ctx, `UPDATE payments SET status='COMPLETED', completed_at=NOW(), updated_at=NOW(), state_version=state_version+1 WHERE id=$1`, p.ID)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	switch p.Purpose {
	case domain.PurposeSubStart, domain.PurposeSubPro:
		tier := domain.TierStart
		if p.Purpose == domain.PurposeSubPro {
			tier = domain.TierPro
		}
		// extend from current expiry if active, else from now
		_, err = tx.Exec(ctx, `UPDATE shops SET subscription_tier=$2,
			subscription_expires_at = CASE WHEN subscription_expires_at IS NOT NULL AND subscription_expires_at > $3 THEN subscription_expires_at + INTERVAL '30 days' ELSE $3 + INTERVAL '30 days' END,
			updated_at=NOW() WHERE id=$1`, p.ShopID, tier, now)
		if err != nil {
			return nil, err
		}
		// re-activate hidden listings up to limit? for paid tiers unlimited; just unhide
		_, err = tx.Exec(ctx, `UPDATE phones SET status='ACTIVE', updated_at=NOW() WHERE shop_id=$1 AND status='HIDDEN'`, p.ShopID)
		if err != nil {
			return nil, err
		}
		var periodStart, periodEnd time.Time
		err = tx.QueryRow(ctx, `SELECT subscription_expires_at - INTERVAL '30 days', subscription_expires_at FROM shops WHERE id=$1`, p.ShopID).Scan(&periodStart, &periodEnd)
		if err != nil {
			return nil, err
		}
		_, err = tx.Exec(ctx, `INSERT INTO subscription_history (shop_id, payment_id, tier, period_start, period_end) VALUES ($1,$2,$3,$4,$5)`, p.ShopID, p.ID, tier, periodStart, periodEnd)
		if err != nil {
			return nil, err
		}
	case domain.PurposeVIPBoost:
		if p.PhoneID == nil {
			return nil, fmt.Errorf("vip boost missing phone_id")
		}
		_, err = tx.Exec(ctx, `UPDATE phones SET vip_until = CASE WHEN vip_until IS NOT NULL AND vip_until > $2 THEN vip_until + INTERVAL '24 hours' ELSE $2 + INTERVAL '24 hours' END, updated_at=NOW() WHERE id=$1 AND shop_id=$3`, *p.PhoneID, now, p.ShopID)
		if err != nil {
			return nil, err
		}
	}

	// ledger entry (double-entry)
	debit := "cash_" + strings.ToLower(string(p.Provider))
	credit := "revenue_subscription"
	if p.Purpose == domain.PurposeVIPBoost {
		credit = "revenue_vip_boost"
	}
	_, err = tx.Exec(ctx, `INSERT INTO ledger_entries (payment_id, debit_account, credit_account, amount_tiyin, memo) VALUES ($1,$2,$3,$4,$5)`,
		p.ID, debit, credit, p.AmountTiyin, string(p.Purpose))
	if err != nil {
		return nil, err
	}

	_, err = tx.Exec(ctx, `INSERT INTO audit_logs (shop_id, action, entity_type, entity_id, meta) VALUES ($1,'PAYMENT_COMPLETED','payment',$2,$3::jsonb)`,
		p.ShopID, p.ID, fmt.Sprintf(`{"provider":"%s","purpose":"%s"}`, p.Provider, p.Purpose))
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	p.Status = domain.PaymentCompleted
	return &p, nil
}

func (r *Repo) CancelPayment(ctx context.Context, provider domain.PaymentProvider, providerTxID string, reason string) error {
	_, err := r.Pool.Exec(ctx, `UPDATE payments SET status='CANCELLED', cancelled_at=NOW(), error_message=$3, updated_at=NOW(), state_version=state_version+1
		WHERE provider=$1 AND provider_tx_id=$2 AND status IN ('PENDING','PROCESSING')`, provider, providerTxID, reason)
	return err
}

func (r *Repo) ExpireSubscriptions(ctx context.Context, freeLimit int) (int64, error) {
	// Hide excess listings for expired shops (keep newest freeLimit active)
	res, err := r.Pool.Exec(ctx, `
		WITH expired AS (
			SELECT id FROM shops
			WHERE subscription_tier <> 'FREE'
			  AND subscription_expires_at IS NOT NULL
			  AND subscription_expires_at < NOW()
		), downgraded AS (
			UPDATE shops SET subscription_tier='FREE', updated_at=NOW() WHERE id IN (SELECT id FROM expired)
			RETURNING id
		), ranked AS (
			SELECT p.id, p.shop_id, ROW_NUMBER() OVER (PARTITION BY p.shop_id ORDER BY p.posted_at DESC) AS rn
			FROM phones p
			JOIN downgraded d ON d.id = p.shop_id
			WHERE p.status = 'ACTIVE'
		)
		UPDATE phones SET status='HIDDEN', updated_at=NOW()
		WHERE id IN (SELECT id FROM ranked WHERE rn > $1)`, freeLimit)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected(), nil
}

func (r *Repo) ShopsExpiringIn(ctx context.Context, within time.Duration) ([]domain.Shop, error) {
	q := `SELECT id, mall_id, owner_user_id, shop_name, coalesce(floor,''), shop_number, coalesce(phone_number,''), telegram_channel_id, coalesce(telegram_channel_title,''), subscription_tier, subscription_expires_at, is_verified, rating_avg, rating_count, free_listing_limit, created_at
	      FROM shops WHERE subscription_tier <> 'FREE' AND subscription_expires_at IS NOT NULL
	      AND subscription_expires_at > NOW() AND subscription_expires_at <= NOW() + $1::interval`
	// pgx interval via seconds
	rows, err := r.Pool.Query(ctx, q, fmt.Sprintf("%f seconds", within.Seconds()))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Shop
	for rows.Next() {
		s, err := scanShop(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *s)
	}
	return out, rows.Err()
}

func (r *Repo) Stats(ctx context.Context) (*domain.Stats, error) {
	s := &domain.Stats{}
	_ = r.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM shops WHERE is_verified=TRUE OR subscription_tier <> 'FREE' OR created_at > NOW()-INTERVAL '365 days'`).Scan(&s.ActiveShops)
	_ = r.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM phones WHERE status='ACTIVE'`).Scan(&s.ActivePhones)
	_ = r.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM search_logs WHERE created_at >= date_trunc('day', NOW())`).Scan(&s.DailySearches)
	_ = r.Pool.QueryRow(ctx, `SELECT COALESCE(SUM(amount_tiyin)/100.0,0) FROM payments WHERE status='COMPLETED' AND completed_at >= date_trunc('day', NOW())`).Scan(&s.DailyRevenueUZS)

	rows, err := r.Pool.Query(ctx, `SELECT coalesce(query,''), COUNT(*) c FROM search_logs WHERE created_at >= NOW()-INTERVAL '7 days' AND query <> '' GROUP BY lower(query) ORDER BY c DESC LIMIT 10`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var m string
			var c int
			if err := rows.Scan(&m, &c); err == nil {
				s.TopSearchedModels = append(s.TopSearchedModels, struct {
					Model string `json:"model"`
					Count int    `json:"count"`
				}{Model: m, Count: c})
			}
		}
	}
	return s, nil
}

func (r *Repo) GetSettingFloat(ctx context.Context, key string, def float64) float64 {
	var v string
	err := r.Pool.QueryRow(ctx, `SELECT value FROM app_settings WHERE key=$1`, key).Scan(&v)
	if err != nil {
		return def
	}
	f, err := strconvParseFloat(v)
	if err != nil {
		return def
	}
	return f
}

func strconvParseFloat(s string) (float64, error) {
	return strconv.ParseFloat(strings.TrimSpace(s), 64)
}

// Ensure imports used
var _ = strconv.ParseFloat
