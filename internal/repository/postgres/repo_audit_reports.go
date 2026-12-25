package postgres

import (
	"context"
	"encoding/json"
)

func (r *Repo) AddAudit(ctx context.Context, actorTgID int64, action, entity string, entityID int64, meta map[string]any) {
	if meta == nil { meta = map[string]any{} }
	b, _ := json.Marshal(meta)
	_, _ = r.Pool.Exec(ctx, `INSERT INTO audit_logs (actor_tg_id, action, entity, entity_id, meta) VALUES ($1,$2,$3,$4,$5::jsonb)`, actorTgID, action, entity, entityID, string(b))
}

type Report struct {
	ID int64 `json:"id"`
	PhoneID *int64 `json:"phone_id,omitempty"`
	ShopID *int64 `json:"shop_id,omitempty"`
	ReporterTgID int64 `json:"reporter_tg_id"`
	Reason string `json:"reason"`
	Details string `json:"details"`
	Status string `json:"status"`
	CreatedAt string `json:"created_at"`
}

func (r *Repo) CreateReport(ctx context.Context, phoneID, shopID *int64, reporterTgID int64, reason, details string) (*Report, error) {
	var rep Report
	err := r.Pool.QueryRow(ctx, `INSERT INTO reports (phone_id, shop_id, reporter_tg_id, reason, details) VALUES ($1,$2,$3,$4,$5)
		RETURNING id, phone_id, shop_id, coalesce(reporter_tg_id,0), reason, coalesce(details,''), status, created_at::text`,
		phoneID, shopID, reporterTgID, reason, details).Scan(&rep.ID,&rep.PhoneID,&rep.ShopID,&rep.ReporterTgID,&rep.Reason,&rep.Details,&rep.Status,&rep.CreatedAt)
	if err != nil { return nil, err }
	return &rep, nil
}

func (r *Repo) ListReports(ctx context.Context, limit int) ([]Report, error) {
	if limit <= 0 { limit = 50 }
	rows, err := r.Pool.Query(ctx, `SELECT id, phone_id, shop_id, coalesce(reporter_tg_id,0), reason, coalesce(details,''), status, created_at::text FROM reports ORDER BY id DESC LIMIT $1`, limit)
	if err != nil { return nil, err }
	defer rows.Close()
	var out []Report
	for rows.Next() {
		var rep Report
		if err := rows.Scan(&rep.ID,&rep.PhoneID,&rep.ShopID,&rep.ReporterTgID,&rep.Reason,&rep.Details,&rep.Status,&rep.CreatedAt); err != nil { return nil, err }
		out = append(out, rep)
	}
	return out, rows.Err()
}

func (r *Repo) UpdateReportStatus(ctx context.Context, id int64, status string) error {
	_, err := r.Pool.Exec(ctx, `UPDATE reports SET status=$2 WHERE id=$1`, id, status)
	return err
}

type AuditLog struct {
	ID int64 `json:"id"`
	ActorTgID int64 `json:"actor_tg_id"`
	Action string `json:"action"`
	Entity string `json:"entity"`
	EntityID int64 `json:"entity_id"`
	Meta string `json:"meta"`
	CreatedAt string `json:"created_at"`
}

func (r *Repo) ListAudit(ctx context.Context, limit int) ([]AuditLog, error) {
	if limit <= 0 { limit = 100 }
	rows, err := r.Pool.Query(ctx, `SELECT id, coalesce(actor_tg_id,0), action, coalesce(entity,''), coalesce(entity_id,0), coalesce(meta::text,'{}'), created_at::text FROM audit_logs ORDER BY id DESC LIMIT $1`, limit)
	if err != nil { return nil, err }
	defer rows.Close()
	var out []AuditLog
	for rows.Next() {
		var a AuditLog
		if err := rows.Scan(&a.ID,&a.ActorTgID,&a.Action,&a.Entity,&a.EntityID,&a.Meta,&a.CreatedAt); err != nil { return nil, err }
		out = append(out,a)
	}
	return out, rows.Err()
}
