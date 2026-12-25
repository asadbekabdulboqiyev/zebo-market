package postgres

import "context"

type Order struct {
	ID int64 `json:"id"`
	PhoneID int64 `json:"phone_id"`
	ShopID int64 `json:"shop_id"`
	BuyerUserID *int64 `json:"buyer_user_id,omitempty"`
	BuyerName string `json:"buyer_name"`
	BuyerPhone string `json:"buyer_phone"`
	BuyerTgID int64 `json:"buyer_tg_id"`
	Note string `json:"note"`
	Status string `json:"status"`
	CreatedAt string `json:"created_at"`
}

func (r *Repo) CreateOrder(ctx context.Context, phoneID int64, buyerUserID *int64, buyerName, buyerPhone string, buyerTgID int64, note string) (*Order, error) {
	var o Order
	err := r.Pool.QueryRow(ctx, `INSERT INTO orders (phone_id, shop_id, buyer_user_id, buyer_name, buyer_phone, buyer_tg_id, note)
		SELECT p.id, p.shop_id, $2,$3,$4,$5,$6 FROM phones p WHERE p.id=$1 AND p.status='ACTIVE'
		RETURNING id, phone_id, shop_id, buyer_user_id, coalesce(buyer_name,''), coalesce(buyer_phone,''), coalesce(buyer_tg_id,0), coalesce(note,''), status, created_at::text`, phoneID, buyerUserID, buyerName, buyerPhone, buyerTgID, note).
		Scan(&o.ID,&o.PhoneID,&o.ShopID,&o.BuyerUserID,&o.BuyerName,&o.BuyerPhone,&o.BuyerTgID,&o.Note,&o.Status,&o.CreatedAt)
	if err != nil { return nil, err }
	return &o, nil
}

func (r *Repo) ListShopOrders(ctx context.Context, shopID int64, limit int) ([]Order, error) {
	if limit <= 0 { limit = 50 }
	rows, err := r.Pool.Query(ctx, `SELECT id, phone_id, shop_id, buyer_user_id, coalesce(buyer_name,''), coalesce(buyer_phone,''), coalesce(buyer_tg_id,0), coalesce(note,''), status, created_at::text FROM orders WHERE shop_id=$1 ORDER BY id DESC LIMIT $2`, shopID, limit)
	if err != nil { return nil, err }
	defer rows.Close()
	var out []Order
	for rows.Next() {
		var o Order
		if err := rows.Scan(&o.ID,&o.PhoneID,&o.ShopID,&o.BuyerUserID,&o.BuyerName,&o.BuyerPhone,&o.BuyerTgID,&o.Note,&o.Status,&o.CreatedAt); err != nil { return nil, err }
		out = append(out, o)
	}
	return out, rows.Err()
}
