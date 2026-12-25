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

func (r *Repo) CreateOrder(ctx context.Context, phoneID int64, buyerUserID *int64, buyerName, buyerPhone string, buyerTgID int64, note, deliveryType string) (*Order, error) {
	if deliveryType == "" { deliveryType = "pickup" }
	var o Order
	err := r.Pool.QueryRow(ctx, `INSERT INTO orders (phone_id, shop_id, buyer_user_id, buyer_name, buyer_phone, buyer_tg_id, note, delivery_type)
		SELECT p.id, p.shop_id, $2,$3,$4,$5,$6,$7 FROM phones p WHERE p.id=$1 AND p.status='ACTIVE'
		RETURNING id, phone_id, shop_id, buyer_user_id, coalesce(buyer_name,''), coalesce(buyer_phone,''), coalesce(buyer_tg_id,0), coalesce(note,''), status, created_at::text`, phoneID, buyerUserID, buyerName, buyerPhone, buyerTgID, note, deliveryType).
		Scan(&o.ID,&o.PhoneID,&o.ShopID,&o.BuyerUserID,&o.BuyerName,&o.BuyerPhone,&o.BuyerTgID,&o.Note,&o.Status,&o.CreatedAt)
	if err != nil { return nil, err }
	return &o, nil
}

type OrderContext struct {
	OwnerTgID int64
	ShopName string
	Brand string
	Model string
	PriceUSD float64
}

func (r *Repo) GetOrderContext(ctx context.Context, orderID int64) (*OrderContext, error) {
	var c OrderContext
	err := r.Pool.QueryRow(ctx, `SELECT u.telegram_id, s.shop_name, coalesce(p.brand,''), coalesce(p.model,''), coalesce(p.price_usd,0)
		FROM orders o
		JOIN shops s ON s.id=o.shop_id
		JOIN users u ON u.id=s.owner_user_id
		JOIN phones p ON p.id=o.phone_id
		WHERE o.id=$1`, orderID).Scan(&c.OwnerTgID,&c.ShopName,&c.Brand,&c.Model,&c.PriceUSD)
	if err != nil { return nil, err }
	return &c, nil
}

func (r *Repo) UpdateOrderStatus(ctx context.Context, orderID, shopID int64, status string) error {
	_, err := r.Pool.Exec(ctx, `UPDATE orders SET status=$3, updated_at=NOW() WHERE id=$1 AND shop_id=$2`, orderID, shopID, status)
	return err
}

func (r *Repo) UpdateOrderStatusByOwner(ctx context.Context, orderID int64, ownerTgID int64, status string) error {
	_, err := r.Pool.Exec(ctx, `UPDATE orders o SET status=$3, updated_at=NOW()
		FROM shops s JOIN users u ON u.id=s.owner_user_id
		WHERE o.id=$1 AND o.shop_id=s.id AND u.telegram_id=$2`, orderID, ownerTgID, status)
	return err
}

func (r *Repo) GetOrderByID(ctx context.Context, orderID int64) (*Order, error) {
	var o Order
	err := r.Pool.QueryRow(ctx, `SELECT id, phone_id, shop_id, buyer_user_id, coalesce(buyer_name,''), coalesce(buyer_phone,''), coalesce(buyer_tg_id,0), coalesce(note,''), status, created_at::text FROM orders WHERE id=$1`, orderID).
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
