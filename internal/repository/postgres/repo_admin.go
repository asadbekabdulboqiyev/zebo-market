package postgres

import (
	"context"
	"fmt"
	"strings"

	"github.com/zebo-market/zebo-market/internal/domain"
)

func (r *Repo) ListAllShops(ctx context.Context) ([]domain.Shop, error) {
	rows, err := r.Pool.Query(ctx, shopSelect()+` ORDER BY s.id DESC LIMIT 200`)
	if err != nil { return nil, err }
	defer rows.Close()
 
	out := []domain.Shop{}
	for rows.Next() {
		s, err := scanShopRow(rows)
		if err != nil { return nil, err }
		out = append(out, *s)
	}
	return out, rows.Err()
}

func (r *Repo) CreateShop(ctx context.Context, mallID int64, shopNumber, name, phone string, ownerTelegramID int64) (*domain.Shop, error) {
	var ownerID *int64
	if ownerTelegramID > 0 {
		var uid int64
		err := r.Pool.QueryRow(ctx, `INSERT INTO users(telegram_id, role) VALUES($1,'seller') ON CONFLICT (telegram_id) DO UPDATE SET role='seller', updated_at=now() RETURNING id`, ownerTelegramID).Scan(&uid)
		if err != nil { return nil, err }
		ownerID = &uid
	}
	var id int64
	err := r.Pool.QueryRow(ctx, `INSERT INTO shops(mall_id, owner_user_id, shop_number, shop_name, phone_number, subscription_tier, is_verified, free_listing_limit, subscription_expires_at)
		VALUES($1,$2,$3,$4,$5,'PRO',true,999, now()+interval '365 days') RETURNING id`, mallID, ownerID, shopNumber, name, phone).Scan(&id)
	if err != nil { return nil, err }
	return r.GetShopByID(ctx, id)
}

func (r *Repo) SetShopOwner(ctx context.Context, shopID int64, ownerTelegramID int64) error {
	var uid int64
	err := r.Pool.QueryRow(ctx, `INSERT INTO users(telegram_id, role) VALUES($1,'seller') ON CONFLICT (telegram_id) DO UPDATE SET role='seller', updated_at=now() RETURNING id`, ownerTelegramID).Scan(&uid)
	if err != nil { return err }
	_, err = r.Pool.Exec(ctx, `UPDATE shops SET owner_user_id=$2, updated_at=now() WHERE id=$1`, shopID, uid)
	return err
}

func (r *Repo) UpdateShopProfile(ctx context.Context, shopID int64, name, phone, desc, hours, mapURL string) error {
	_, err := r.Pool.Exec(ctx, `UPDATE shops SET shop_name=$2, phone_number=$3, description=$4, working_hours=$5, map_url=$6, updated_at=now() WHERE id=$1`, shopID, name, phone, desc, hours, mapURL)
	return err
}

func (r *Repo) UpdateShopField(ctx context.Context, shopID int64, field string, value string) error {
	allowed := map[string]bool{"shop_name":true,"description":true,"phone_number":true,"map_url":true,"working_hours":true,"cover_url":true}
	if !allowed[field] { return fmt.Errorf("not allowed") }
	_, err := r.Pool.Exec(ctx, fmt.Sprintf("UPDATE shops SET %s=$2, updated_at=now() WHERE id=$1", field), shopID, value)
	return err
}

func (r *Repo) DeletePhone(ctx context.Context, phoneID int64) error { _, err := r.Pool.Exec(ctx, `DELETE FROM phones WHERE id=$1`, phoneID); return err }
func (r *Repo) SetPhoneVIP(ctx context.Context, phoneID int64, days int) error {
	_, err := r.Pool.Exec(ctx, `UPDATE phones SET is_vip=true, vip_until=now()+($2||' days')::interval, updated_at=now() WHERE id=$1`, phoneID, days)
	return err
}
func (r *Repo) ExtendSubscription(ctx context.Context, shopID int64, days int) error {
	_, err := r.Pool.Exec(ctx, `UPDATE shops SET subscription_expires_at = GREATEST(COALESCE(subscription_expires_at,now()), now()) + ($2||' days')::interval, subscription_tier='PRO', updated_at=now() WHERE id=$1`, shopID, days)
	return err
}
func (r *Repo) SetPhonePriceAdmin(ctx context.Context, phoneID int64, priceUSD float64, rate float64) error {
	if rate <= 0 { rate = 12600 }
	_, err := r.Pool.Exec(ctx, `UPDATE phones SET price_usd=$2, price_uzs=$3, exchange_rate=$4, updated_at=now() WHERE id=$1`, phoneID, priceUSD, priceUSD*rate, rate)
	return err
}
func (r *Repo) ListRecentPhones(ctx context.Context, limit int) ([]domain.Phone, error) {
	if limit <= 0 || limit > 50 { limit = 15 }
	rows, err := r.Pool.Query(ctx, `SELECT p.id, COALESCE(p.brand,''), COALESCE(p.model,''), COALESCE(p.price_usd,0), COALESCE(s.shop_name,''), p.status::text
		FROM phones p JOIN shops s ON s.id=p.shop_id ORDER BY p.id DESC LIMIT $1`, limit)
	if err != nil { return nil, err }
	defer rows.Close()
 
	out := []domain.Phone{}
	for rows.Next() { var p domain.Phone; if err:=rows.Scan(&p.ID,&p.Brand,&p.Model,&p.PriceUSD,&p.ShopName,&p.Status); err!=nil {return nil,err}; out=append(out,p) }
	return out, rows.Err()
}

func (r *Repo) AdminSetPhoneSold(ctx context.Context, phoneID int64) error {
	_, err := r.Pool.Exec(ctx, `UPDATE phones SET is_sold=true, status='SOLD', updated_at=now() WHERE id=$1`, phoneID)
	return err
}

func (r *Repo) GetShopByIDSimple(ctx context.Context, id int64) (*domain.Shop, error) { return r.GetShopByID(ctx, id) }

func (r *Repo) FindShopName(ctx context.Context, q string) ([]domain.Shop, error) {
	rows, err := r.Pool.Query(ctx, shopSelect()+` WHERE lower(s.shop_name) LIKE $1 ORDER BY s.id LIMIT 20`, "%"+strings.ToLower(q)+"%")
	if err != nil { return nil, err }
	defer rows.Close()
 
	out := []domain.Shop{}
	for rows.Next() { s, err := scanShopRow(rows); if err!=nil {return nil,err}; out=append(out,*s) }
	return out, rows.Err()
}

func (r *Repo) SetShopBlocked(ctx context.Context, shopID int64, blocked bool) error {
	_, err := r.Pool.Exec(ctx, `UPDATE shops SET is_blocked=$2, updated_at=now() WHERE id=$1`, shopID, blocked)
	return err
}
func (r *Repo) SetShopFeatured(ctx context.Context, shopID int64, featured bool) error {
	_, err := r.Pool.Exec(ctx, `UPDATE shops SET is_featured=$2, updated_at=now() WHERE id=$1`, shopID, featured)
	return err
}
func (r *Repo) DeleteShop(ctx context.Context, shopID int64) error {
	_, err := r.Pool.Exec(ctx, `DELETE FROM shops WHERE id=$1`, shopID)
	return err
}
func (r *Repo) SetPhoneFeatured(ctx context.Context, phoneID int64, featured bool) error {
	_, err := r.Pool.Exec(ctx, `UPDATE phones SET is_featured=$2, updated_at=now() WHERE id=$1`, phoneID, featured)
	return err
}
func (r *Repo) SetPhoneDiscount(ctx context.Context, phoneID int64, discount int) error {
	_, err := r.Pool.Exec(ctx, `UPDATE phones SET discount_percent=$2, updated_at=now() WHERE id=$1`, phoneID, discount)
	return err
}
func (r *Repo) AddPromotion(ctx context.Context, shopID *int64, title, subtitle string, discount int, days int) error {
	_, err := r.Pool.Exec(ctx, `INSERT INTO promotions(shop_id,title,subtitle,discount_percent,ends_at) VALUES($1,$2,$3,$4, CASE WHEN $5>0 THEN now()+($5||' days')::interval ELSE NULL END)`, shopID, title, subtitle, discount, days)
	return err
}
func (r *Repo) ListPromotions(ctx context.Context) ([]map[string]any, error) {
	rows, err := r.Pool.Query(ctx, `SELECT p.id, COALESCE(p.title,''), COALESCE(p.subtitle,''), COALESCE(p.discount_percent,0), COALESCE(s.shop_name,''), COALESCE(p.is_active,true)
		FROM promotions p LEFT JOIN shops s ON s.id=p.shop_id WHERE p.is_active=true AND (p.ends_at IS NULL OR p.ends_at>now()) ORDER BY p.created_at DESC LIMIT 30`)
	if err != nil { return nil, err }
	defer rows.Close()
 
	out := []map[string]any{}
	for rows.Next() {
		var id int64; var title, sub, shop string; var disc int; var active bool
		if err:=rows.Scan(&id,&title,&sub,&disc,&shop,&active); err!=nil {return nil,err}
		out = append(out, map[string]any{"id":id,"title":title,"subtitle":sub,"discount_percent":disc,"shop_name":shop,"is_active":active})
	}
	return out, rows.Err()
}
func (r *Repo) DeletePromotion(ctx context.Context, id int64) error { _, err := r.Pool.Exec(ctx, `UPDATE promotions SET is_active=false WHERE id=$1`, id); return err }
func (r *Repo) SetSetting(ctx context.Context, key, value string) error {
	_, err := r.Pool.Exec(ctx, `INSERT INTO site_settings(key,value,updated_at) VALUES($1,$2,now()) ON CONFLICT(key) DO UPDATE SET value=EXCLUDED.value, updated_at=now()`, key, value)
	return err
}
func (r *Repo) GetSetting(ctx context.Context, key, def string) string {
	var v string
	err := r.Pool.QueryRow(ctx, `SELECT value FROM site_settings WHERE key=$1`, key).Scan(&v)
	if err != nil { return def }
	return v
}
