package httptransport

import (
	"os"
	"io"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/zebo-market/zebo-market/internal/domain"
	"github.com/zebo-market/zebo-market/internal/payment"
	"github.com/zebo-market/zebo-market/internal/repository/postgres"
)

type Server struct {
	Repo        *postgres.Repo
	BotToken    string
	InitDataMax time.Duration
	Payme       *payment.Payme
	Click       *payment.Click
	Admins      map[int64]bool
	Logger      *slog.Logger
}

func NewServer(repo *postgres.Repo, botToken string, maxAge time.Duration, payme *payment.Payme, click *payment.Click, admins []int64, logger *slog.Logger) *Server {
	m := make(map[int64]bool)
	for _, id := range admins {
		m[id] = true
	}
	return &Server{Repo: repo, BotToken: botToken, InitDataMax: maxAge, Payme: payme, Click: click, Admins: m, Logger: logger}
}

func (s *Server) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.RealIP, middleware.Logger, middleware.Recoverer, middleware.Timeout(30*time.Second))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://zebo-market.pages.dev", "https://*.zebo-market.pages.dev", "https://*.onrender.com", "http://localhost:*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Requested-With", "X-Admin-Code"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, map[string]any{"status":"ok","time":time.Now().UTC().Format(time.RFC3339)}) })

	r.Route("/api/v1", func(r chi.Router) {
		r.Use(RateLimit(120, time.Minute))
		r.Use(OptionalWebAppAuth(s.BotToken, s.InitDataMax))

		r.Get("/malls", s.handleMalls)
		r.Get("/shops", s.handleShops)
		r.Get("/shops/{id}", s.handleGetShop)
		r.Get("/shops/{id}/phones", s.handleShopPhones)
		r.Get("/phones", s.handleSearchPhones)
		r.Get("/phones/{id}", s.handleGetPhone)
		r.Post("/search/log", s.handleSearchLog)
		r.Post("/orders", s.handleCreateOrder)
		r.Post("/reports", s.handleCreateReport)
		r.Get("/promotions", s.handlePromotions)
		r.Get("/settings", s.handleSettings)
		r.Get("/tg/file/{fileID}", s.handleTGFile)
		r.Get("/images/{id}", s.handleImage)

		// Authenticated endpoints
		r.Group(func(r chi.Router) {
			r.Use(WebAppAuth(s.BotToken, s.InitDataMax))
			r.Get("/me", s.handleMe)
			r.Get("/me/shop", s.handleMyShop)
			r.Get("/me/shop/orders", s.handleMyShopOrders)
			r.Post("/me/shop/orders/{id}/status", s.handleMyShopOrderStatus)
			r.Post("/me/shop/profile", s.handleUpdateMyShopProfile)
			r.Post("/me/shop/phones", s.handleCreateMyPhone)
			r.Post("/me/shop/phones/{id}", s.handleUpdateMyPhone)
			r.Post("/me/shop/phones/{id}/sold", s.handleMyPhoneSold)
			r.Post("/me/shop/phones/{id}/price", s.handleMyPhonePrice)
			r.Delete("/me/shop/phones/{id}", s.handleMyPhoneDelete)
			r.Post("/me/shop/upload", s.handleMyShopUpload)
			r.Post("/requests", s.handleCreateRequest)
		})

		// Payment webhooks (no webapp auth; provider auth instead)
		r.Post("/payments/payme", s.handlePayme)
		r.Post("/payments/click/prepare", s.handleClickPrepare)
		r.Post("/payments/click/complete", s.handleClickComplete)

		// Admin (protected by admin code / Telegram admin)
		r.Group(func(r chi.Router) {
			r.Get("/admin/stats", s.handleAdminStats)
			r.Get("/admin/reports", s.handleAdminReports)
			r.Post("/admin/reports/{id}/status", s.handleAdminReportStatus)
			r.Get("/admin/audit", s.handleAdminAudit)
			r.Get("/admin/orders", s.handleAdminOrders)
			r.Get("/admin/shops", s.handleAdminShops)
			r.Post("/admin/shops/{id}/block", s.handleAdminBlockShop)
			r.Post("/admin/shops/{id}/unblock", s.handleAdminUnblockShop)
		})
	})

	return r
}

func (s *Server) handleMalls(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "public, max-age=60, stale-while-revalidate=300")
	malls, err := s.Repo.ListMalls(r.Context())
	if err != nil {
		httpError(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"items": malls})
}

func (s *Server) handleShops(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "public, max-age=30, stale-while-revalidate=120")
	mall := strings.TrimSpace(r.URL.Query().Get("mall"))
	items, err := s.Repo.ListShops(r.Context(), mall)
	if err != nil { httpError(w, 500, err.Error()); return }
	writeJSON(w, 200, map[string]any{"items": items})
}

func (s *Server) handleGetShop(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "public, max-age=30, stale-while-revalidate=120")
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil { httpError(w, 400, "invalid id"); return }
	shop, err := s.Repo.GetShopByID(r.Context(), id)
	if err != nil { httpError(w, 500, err.Error()); return }
	if shop == nil { httpError(w, 404, "not found"); return }
	writeJSON(w, 200, shop)
}

func (s *Server) handleShopPhones(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "public, max-age=20, stale-while-revalidate=60")
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil { httpError(w, 400, "invalid id"); return }
	shop, err := s.Repo.GetShopByID(r.Context(), id)
	if err != nil { httpError(w, 500, err.Error()); return }
	if shop == nil { httpError(w, 404, "not found"); return }
	// reuse search by shop via direct query
	q := r.URL.Query()
	f := domain.SearchFilter{MallSlug: shop.MallSlug, Sort: q.Get("sort")}
	f.Limit, _ = strconv.Atoi(q.Get("limit"))
	f.Offset, _ = strconv.Atoi(q.Get("offset"))
	if f.Limit <= 0 { f.Limit = 100 }
	// simple list by shop id
	rows, err := s.Repo.Pool.Query(r.Context(), basePhoneSelectForShop()+" WHERE p.shop_id=$1 AND p.status='ACTIVE' ORDER BY (p.vip_until IS NOT NULL AND p.vip_until > NOW()) DESC, p.posted_at DESC LIMIT $2 OFFSET $3", id, f.Limit, f.Offset)
	if err != nil { httpError(w, 500, err.Error()); return }
	defer rows.Close()
	var items []domain.Phone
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
		if err != nil { httpError(w, 500, err.Error()); return }
		items = append(items, p)
	}
	if items == nil { items = []domain.Phone{} }
	writeJSON(w, 200, map[string]any{"shop": shop, "items": items, "total": len(items)})
}

func basePhoneSelectForShop() string {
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

func (s *Server) handleSearchPhones(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := domain.SearchFilter{
		Query:     strings.TrimSpace(q.Get("q")),
		MallSlug:  q.Get("mall"),
		Brand:     q.Get("brand"),
		Model:     q.Get("model"),
		Condition: q.Get("condition"),
		Sort:      q.Get("sort"),
	}
	f.StorageGB, _ = strconv.Atoi(q.Get("storage"))
	f.MinBattery, _ = strconv.Atoi(q.Get("min_battery"))
	f.MinPrice, _ = strconv.ParseFloat(q.Get("min_price"), 64)
	f.MaxPrice, _ = strconv.ParseFloat(q.Get("max_price"), 64)
	f.Limit, _ = strconv.Atoi(q.Get("limit"))
	f.Offset, _ = strconv.Atoi(q.Get("offset"))

	items, total, err := s.Repo.SearchPhones(r.Context(), f)
	if err != nil {
		httpError(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"items": items, "total": total, "limit": f.Limit, "offset": f.Offset})
}

func (s *Server) handleGetPhone(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httpError(w, 400, "invalid id")
		return
	}
	ph, err := s.Repo.GetPhoneByID(r.Context(), id)
	if err != nil {
		httpError(w, 500, err.Error())
		return
	}
	if ph == nil {
		httpError(w, 404, "not found")
		return
	}
	writeJSON(w, 200, ph)
}

func (s *Server) handleSearchLog(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Query        string         `json:"query"`
		Filters      map[string]any `json:"filters"`
		ResultsCount int            `json:"results_count"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	fb, _ := json.Marshal(body.Filters)
	var userID *int64
	if initData := InitDataFromContext(r.Context()); initData != nil {
		// resolve user id if exists
		u, err := s.Repo.GetUserByTelegramID(r.Context(), initData.User.ID)
		if err == nil && u != nil {
			userID = &u.ID
		}
	}
	_ = s.Repo.LogSearch(r.Context(), userID, body.Query, string(fb), body.ResultsCount)
	writeJSON(w, 200, map[string]string{"ok": "true"})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	initData := InitDataFromContext(r.Context())
	if initData == nil {
		httpError(w, 401, "unauthorized")
		return
	}
	u, err := s.Repo.UpsertUser(r.Context(), initData.User.ID, initData.User.Username, initData.User.FirstName, initData.User.LastName, initData.User.LanguageCode)
	if err != nil {
		httpError(w, 500, err.Error())
		return
	}
	shop, _ := s.Repo.GetShopByOwner(r.Context(), u.ID)
	writeJSON(w, 200, map[string]any{"user": u, "shop": shop, "init_data_auth_date": initData.AuthDate})
}

func (s *Server) handleCreateRequest(w http.ResponseWriter, r *http.Request) {
	initData := InitDataFromContext(r.Context())
	if initData == nil {
		httpError(w, 401, "unauthorized")
		return
	}
	var body struct {
		MallID      *int64   `json:"mall_id"`
		Brand       string   `json:"brand"`
		Model       string   `json:"model"`
		StorageGB   *int     `json:"storage_gb"`
		Condition   string   `json:"condition"`
		MinBattery  *int     `json:"min_battery"`
		MaxPriceUZS *float64 `json:"max_price_uzs"`
		BudgetText  string   `json:"budget_text"`
		Notes       string   `json:"notes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpError(w, 400, "invalid json")
		return
	}
	u, err := s.Repo.UpsertUser(r.Context(), initData.User.ID, initData.User.Username, initData.User.FirstName, initData.User.LastName, initData.User.LanguageCode)
	if err != nil {
		httpError(w, 500, err.Error())
		return
	}

	var cond *string
	if body.Condition != "" {
		cond = &body.Condition
	}
	var reqID int64
	err = s.Repo.Pool.QueryRow(r.Context(), `INSERT INTO buyer_requests (buyer_user_id, mall_id, brand, model, storage_gb, condition, min_battery, max_price_uzs, budget_text, notes)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id`,
		u.ID, body.MallID, body.Brand, body.Model, body.StorageGB, cond, body.MinBattery, body.MaxPriceUZS, body.BudgetText, body.Notes).Scan(&reqID)
	if err != nil {
		httpError(w, 500, err.Error())
		return
	}
	// Dispatch is handled by bot/worker in production; API acknowledges creation.
	writeJSON(w, 201, map[string]any{"id": reqID, "status": "OPEN"})
}

func (s *Server) adminAllowed(r *http.Request) bool {
	code := os.Getenv("ADMIN_PANEL_CODE")
	if code == "" { code = "zebo2026" }
	if r.Header.Get("X-Admin-Code") == code { return true }
	initData := InitDataFromContext(r.Context())
	return initData != nil && s.Admins[initData.User.ID]
}

func (s *Server) handleAdminStats(w http.ResponseWriter, r *http.Request) {
	if !s.adminAllowed(r) {
		httpError(w, 403, "forbidden")
		return
	}
	stats, err := s.Repo.Stats(r.Context())
	if err != nil {
		httpError(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, stats)
}

func (s *Server) handleAdminReports(w http.ResponseWriter, r *http.Request) {
	if !s.adminAllowed(r) { httpError(w, 403, "forbidden"); return }
	items, err := s.Repo.ListReports(r.Context(), 100)
	if err != nil { httpError(w, 500, err.Error()); return }
	writeJSON(w, 200, map[string]any{"items": items})
}

func (s *Server) handleAdminAudit(w http.ResponseWriter, r *http.Request) {
	if !s.adminAllowed(r) { httpError(w, 403, "forbidden"); return }
	items, err := s.Repo.ListAudit(r.Context(), 200)
	if err != nil { httpError(w,500,err.Error()); return }
	writeJSON(w,200,map[string]any{"items":items})
}

func (s *Server) handleAdminReportStatus(w http.ResponseWriter, r *http.Request) {
	if !s.adminAllowed(r) { httpError(w, 403, "forbidden"); return }
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	var body struct { Status string `json:"status"` }
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil { httpError(w,400,"bad json"); return }
	status := strings.ToUpper(strings.TrimSpace(body.Status))
	if status == "" { status = "REVIEWED" }
	if err := s.Repo.UpdateReportStatus(r.Context(), id, status); err != nil { httpError(w,500,err.Error()); return }
	var actor int64
	if initData := InitDataFromContext(r.Context()); initData != nil { actor = initData.User.ID }
	s.Repo.AddAudit(r.Context(), actor, "report_status", "report", id, map[string]any{"status":status})
	writeJSON(w,200,map[string]any{"ok":true})
}

func (s *Server) handleAdminOrders(w http.ResponseWriter, r *http.Request) {
	if !s.adminAllowed(r) { httpError(w,403,"forbidden"); return }
	rows, err := s.Repo.Pool.Query(r.Context(), `SELECT o.id, o.phone_id, o.shop_id, coalesce(o.buyer_name,''), coalesce(o.buyer_phone,''), coalesce(o.note,''), o.status, o.created_at::text, coalesce(s.shop_name,''), coalesce(p.brand,''), coalesce(p.model,'') FROM orders o LEFT JOIN shops s ON s.id=o.shop_id LEFT JOIN phones p ON p.id=o.phone_id ORDER BY o.id DESC LIMIT 100`)
	if err != nil { httpError(w,500,err.Error()); return }
	defer rows.Close()
	type O struct { ID int64 `json:"id"`; PhoneID int64 `json:"phone_id"`; ShopID int64 `json:"shop_id"`; BuyerName string `json:"buyer_name"`; BuyerPhone string `json:"buyer_phone"`; Note string `json:"note"`; Status string `json:"status"`; CreatedAt string `json:"created_at"`; ShopName string `json:"shop_name"`; Brand string `json:"brand"`; Model string `json:"model"` }
	var out []O
	for rows.Next() { var o O; if err:=rows.Scan(&o.ID,&o.PhoneID,&o.ShopID,&o.BuyerName,&o.BuyerPhone,&o.Note,&o.Status,&o.CreatedAt,&o.ShopName,&o.Brand,&o.Model); err!=nil { httpError(w,500,err.Error()); return }; out=append(out,o) }
	writeJSON(w,200,map[string]any{"items":out})
}

func (s *Server) handleAdminShops(w http.ResponseWriter, r *http.Request) {
	if !s.adminAllowed(r) { httpError(w,403,"forbidden"); return }
	rows, err := s.Repo.Pool.Query(r.Context(), `SELECT s.id, s.shop_name, coalesce(s.phone_number,''), coalesce(m.name,''), s.shop_number, s.is_blocked, coalesce(s.subscription_tier,''), (SELECT count(*) FROM phones p WHERE p.shop_id=s.id AND p.status='ACTIVE') FROM shops s JOIN malls m ON m.id=s.mall_id ORDER BY s.id DESC LIMIT 200`)
	if err != nil { httpError(w,500,err.Error()); return }
	defer rows.Close()
	type S struct { ID int64 `json:"id"`; ShopName string `json:"shop_name"`; Phone string `json:"phone_number"`; Mall string `json:"mall_name"`; ShopNumber int `json:"shop_number"`; IsBlocked bool `json:"is_blocked"`; Tier string `json:"subscription_tier"`; ActiveListings int `json:"active_listings"` }
	var out []S
	for rows.Next() { var x S; if err:=rows.Scan(&x.ID,&x.ShopName,&x.Phone,&x.Mall,&x.ShopNumber,&x.IsBlocked,&x.Tier,&x.ActiveListings); err!=nil { httpError(w,500,err.Error()); return }; out=append(out,x) }
	writeJSON(w,200,map[string]any{"items":out})
}

func (s *Server) handleAdminBlockShop(w http.ResponseWriter, r *http.Request) {
	if !s.adminAllowed(r) { httpError(w,403,"forbidden"); return }
	id,_ := strconv.ParseInt(chi.URLParam(r,"id"),10,64)
	_, err := s.Repo.Pool.Exec(r.Context(), `UPDATE shops SET is_blocked=true, updated_at=NOW() WHERE id=$1`, id)
	if err != nil { httpError(w,500,err.Error()); return }
	s.Repo.AddAudit(r.Context(),0,"shop_block","shop",id,nil)
	writeJSON(w,200,map[string]any{"ok":true})
}

func (s *Server) handleAdminUnblockShop(w http.ResponseWriter, r *http.Request) {
	if !s.adminAllowed(r) { httpError(w,403,"forbidden"); return }
	id,_ := strconv.ParseInt(chi.URLParam(r,"id"),10,64)
	_, err := s.Repo.Pool.Exec(r.Context(), `UPDATE shops SET is_blocked=false, updated_at=NOW() WHERE id=$1`, id)
	if err != nil { httpError(w,500,err.Error()); return }
	s.Repo.AddAudit(r.Context(),0,"shop_unblock","shop",id,nil)
	writeJSON(w,200,map[string]any{"ok":true})
}

func (s *Server) handlePayme(w http.ResponseWriter, r *http.Request) {
	s.Payme.Handle(w, r)
}

func (s *Server) handleClickPrepare(w http.ResponseWriter, r *http.Request) {
	s.Click.HandlePrepare(w, r)
}
func (s *Server) handleClickComplete(w http.ResponseWriter, r *http.Request) {
	s.Click.HandleComplete(w, r)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func httpError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// Unused but handy for handlers that need ctx
var _ = context.Background

func (s *Server) handlePromotions(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "public, max-age=30, stale-while-revalidate=120")
	items, err := s.Repo.ListPromotions(r.Context())
	if err != nil { httpError(w, 500, err.Error()); return }
	writeJSON(w, 200, map[string]any{"items": items})
}

func (s *Server) handleSettings(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "public, max-age=30, stale-while-revalidate=120")
	banner := s.Repo.GetSetting(r.Context(), "banner_text", "Zebo Market — telefon narxlari bir joyda")
	ticker := s.Repo.GetSetting(r.Context(), "ticker_enabled", "1")
	writeJSON(w, 200, map[string]any{"banner_text": banner, "ticker_enabled": ticker == "1"})
}

func (s *Server) handleCreateOrder(w http.ResponseWriter, r *http.Request) {
	var body struct {
		PhoneID int64 `json:"phone_id"`
		Name string `json:"name"`
		Phone string `json:"phone"`
		Note string `json:"note"`
		DeliveryType string `json:"delivery_type"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil { httpError(w,400,"bad json"); return }
	if body.PhoneID == 0 || (strings.TrimSpace(body.Name)=="" && strings.TrimSpace(body.Phone)=="") { httpError(w,400,"phone_id and name/phone required"); return }
	var buyerUserID *int64
	var tgID int64
	if initData := InitDataFromContext(r.Context()); initData != nil && initData.User.ID != 0 {
		u, err := s.Repo.UpsertUser(r.Context(), initData.User.ID, initData.User.Username, initData.User.FirstName, initData.User.LastName, initData.User.LanguageCode)
		if err == nil && u != nil { buyerUserID = &u.ID; tgID = initData.User.ID; if body.Name=="" { body.Name = strings.TrimSpace(u.FirstName+" "+u.LastName) } }
	}
	o, err := s.Repo.CreateOrder(r.Context(), body.PhoneID, buyerUserID, strings.TrimSpace(body.Name), strings.TrimSpace(body.Phone), tgID, strings.TrimSpace(body.Note), strings.TrimSpace(body.DeliveryType))
	if err != nil { httpError(w, 400, err.Error()); return }
	s.Repo.AddAudit(r.Context(), tgID, "order_create", "order", o.ID, map[string]any{"phone_id": o.PhoneID, "shop_id": o.ShopID})
	// notify shop owner (best effort)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second); defer cancel()
		oc, err := s.Repo.GetOrderContext(ctx, o.ID)
		if err != nil || oc == nil || oc.OwnerTgID == 0 { return }
		delivery := body.DeliveryType
		if delivery == "" { delivery = "pickup" }
		msg := fmt.Sprintf("Yangi buyurtma/bron!\n\nMahsulot: %s %s\nMijoz: %s\nTelefon: %s\nIzoh: %s\nYetkazish: %s\n\nBuyurtma #%d", oc.Brand, oc.Model, o.BuyerName, o.BuyerPhone, o.Note, delivery, o.ID)
		payload := map[string]any{
			"chat_id": oc.OwnerTgID,
			"text": msg,
			"parse_mode":"HTML",
			"reply_markup": map[string]any{
				"inline_keyboard": []any{
					[]any{map[string]any{"text":"✅ Qabul qilish","callback_data":fmt.Sprintf("order_accept:%d", o.ID)}, map[string]any{"text":"❌ Bekor","callback_data":fmt.Sprintf("order_reject:%d", o.ID)}},
				},
			},
		}
		b, _ := json.Marshal(payload)
		_, _ = http.Post("https://api.telegram.org/bot"+s.BotToken+"/sendMessage", "application/json", strings.NewReader(string(b)))
	}()
	writeJSON(w, 201, map[string]any{"ok":true, "order": o})
}

func (s *Server) handleCreateReport(w http.ResponseWriter, r *http.Request) {
	var body struct { PhoneID *int64 `json:"phone_id"`; ShopID *int64 `json:"shop_id"`; Reason string `json:"reason"`; Details string `json:"details"` }
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil { httpError(w,400,"bad json"); return }
	body.Reason = strings.TrimSpace(body.Reason)
	body.Details = strings.TrimSpace(body.Details)
	if body.Reason == "" { httpError(w,400,"reason required"); return }
	var tgID int64
	if initData := InitDataFromContext(r.Context()); initData != nil { tgID = initData.User.ID }
	rep, err := s.Repo.CreateReport(r.Context(), body.PhoneID, body.ShopID, tgID, body.Reason, body.Details)
	if err != nil { httpError(w,500,err.Error()); return }
	s.Repo.AddAudit(r.Context(), tgID, "report_create", "report", rep.ID, map[string]any{"phone_id": body.PhoneID, "shop_id": body.ShopID, "reason": body.Reason})
	writeJSON(w,201,map[string]any{"ok":true,"report":rep})
}

func (s *Server) handleMyShopOrderStatus(w http.ResponseWriter, r *http.Request) {
	initData := InitDataFromContext(r.Context())
	if initData == nil || initData.User.ID == 0 { httpError(w,401,"unauthorized"); return }
	orderID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || orderID <= 0 { httpError(w,400,"bad id"); return }
	var body struct { Status string `json:"status"` }
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil { httpError(w,400,"bad json"); return }
	status := strings.ToUpper(strings.TrimSpace(body.Status))
	allowed := map[string]bool{"NEW":true,"ACCEPTED":true,"CONTACTED":true,"SOLD":true,"CANCELLED":true,"REJECTED":true}
	if !allowed[status] { httpError(w,400,"bad status"); return }
	if err := s.Repo.UpdateOrderStatusByOwner(r.Context(), orderID, initData.User.ID, status); err != nil { httpError(w,500,err.Error()); return }
	s.Repo.AddAudit(r.Context(), initData.User.ID, "order_status", "order", orderID, map[string]any{"status":status})
	writeJSON(w,200,map[string]any{"ok":true})
}

func (s *Server) handleMyShopOrders(w http.ResponseWriter, r *http.Request) {
	initData := InitDataFromContext(r.Context())
	if initData == nil || initData.User.ID == 0 { httpError(w, 401, "unauthorized"); return }
	u, err := s.Repo.UpsertUser(r.Context(), initData.User.ID, initData.User.Username, initData.User.FirstName, initData.User.LastName, initData.User.LanguageCode)
	if err != nil { httpError(w, 500, err.Error()); return }
	shop, err := s.Repo.GetShopByOwner(r.Context(), u.ID)
	if err != nil || shop == nil { httpError(w, 403, "shop_not_found"); return }
	orders, err := s.Repo.ListShopOrders(r.Context(), shop.ID, 100)
	if err != nil { httpError(w, 500, err.Error()); return }
	if orders == nil { orders = []postgres.Order{} }
	writeJSON(w, 200, map[string]any{"items": orders})
}

func (s *Server) handleTGFile(w http.ResponseWriter, r *http.Request) {
	fileID := chi.URLParam(r, "fileID")
	if fileID == "" { httpError(w, 400, "file_id required"); return }
	// Resolve Telegram file path
	api := fmt.Sprintf("https://api.telegram.org/bot%s/getFile?file_id=%s", s.BotToken, fileID)
	resp, err := http.Get(api)
	if err != nil { httpError(w, 502, "telegram error"); return }
	defer resp.Body.Close()
	var gr struct { Ok bool `json:"ok"`; Result struct { FilePath string `json:"file_path"` } `json:"result"` }
	if err := json.NewDecoder(resp.Body).Decode(&gr); err != nil || !gr.Ok || gr.Result.FilePath == "" { httpError(w, 404, "file not found"); return }
	fileURL := fmt.Sprintf("https://api.telegram.org/file/bot%s/%s", s.BotToken, gr.Result.FilePath)
	// proxy bytes (simple)
	fr, err := http.Get(fileURL)
	if err != nil { httpError(w, 502, "fetch failed"); return }
	defer fr.Body.Close()
	w.Header().Set("Content-Type", fr.Header.Get("Content-Type"))
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.WriteHeader(fr.StatusCode)
	_, _ = io.Copy(w, fr.Body)
}

func (s *Server) handleMyShop(w http.ResponseWriter, r *http.Request) {
	initData := InitDataFromContext(r.Context())
	if initData == nil || initData.User.ID == 0 { httpError(w, 401, "unauthorized"); return }
	u, err := s.Repo.UpsertUser(r.Context(), initData.User.ID, initData.User.Username, initData.User.FirstName, initData.User.LastName, initData.User.LanguageCode)
	if err != nil { httpError(w, 500, err.Error()); return }
	shop, err := s.Repo.GetShopByOwner(r.Context(), u.ID)
	if err != nil { httpError(w, 500, err.Error()); return }
	if shop == nil { writeJSON(w, 200, map[string]any{"shop": nil}); return }
	phones, _ := s.Repo.ListShopPhones(r.Context(), shop.ID, 100)
	writeJSON(w, 200, map[string]any{"shop": shop, "phones": phones})
}

type createPhoneReq struct {
	Brand string `json:"brand"`
	Model string `json:"model"`
	StorageGB int `json:"storage_gb"`
	RAMGB int `json:"ram_gb"`
	Condition string `json:"condition"`
	PriceUSD float64 `json:"price_usd"`
	BatteryHealth *int `json:"battery_health"`
	Description string `json:"description"`
	ImageURL string `json:"image_url"`
}

func (s *Server) handleCreateMyPhone(w http.ResponseWriter, r *http.Request) {
	initData := InitDataFromContext(r.Context())
	if initData == nil || initData.User.ID == 0 { httpError(w, 401, "unauthorized"); return }
	u, err := s.Repo.UpsertUser(r.Context(), initData.User.ID, initData.User.Username, initData.User.FirstName, initData.User.LastName, initData.User.LanguageCode)
	if err != nil { httpError(w, 500, err.Error()); return }
	shop, err := s.Repo.GetShopByOwner(r.Context(), u.ID)
	if err != nil { httpError(w, 500, err.Error()); return }
	if shop == nil { httpError(w, 403, "shop_not_found"); return }
	var req createPhoneReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil { httpError(w, 400, "bad json"); return }
	if strings.TrimSpace(req.Brand) == "" || strings.TrimSpace(req.Model) == "" || req.PriceUSD <= 0 {
		httpError(w, 400, "brand, model, price_usd required"); return
	}
	rate := 12600.0
	priceUZS := req.PriceUSD * rate
	var storage, ram *int
	if req.StorageGB>0 { storage = &req.StorageGB }
	if req.RAMGB>0 { ram = &req.RAMGB }
	cond := strings.ToUpper(strings.TrimSpace(req.Condition))
	if cond != "NEW" { cond = "USED" }
	p := postgres.UpsertPhoneParams{
		ShopID: shop.ID, MallID: shop.MallID,
		RawText: fmt.Sprintf("%s %s %dGB $%.0f", req.Brand, req.Model, req.StorageGB, req.PriceUSD),
		Brand: req.Brand, Model: req.Model, ModelCanonical: strings.ToLower(strings.TrimSpace(req.Model)),
		StorageGB: storage, RAMGB: ram,
		Condition: domain.PhoneCondition(cond),
		BatteryHealth: req.BatteryHealth,
		PriceUSD: &req.PriceUSD, PriceUZS: &priceUZS, ExchangeRate: &rate,
		ImageURL: strings.TrimSpace(req.ImageURL),
	}
	phone, err := s.Repo.UpsertPhoneFromChannel(r.Context(), p)
	if err != nil { httpError(w, 500, err.Error()); return }
	writeJSON(w, 201, map[string]any{"ok":true, "phone": phone})
}

func (s *Server) handleMyPhoneSold(w http.ResponseWriter, r *http.Request) {
	initData := InitDataFromContext(r.Context())
	if initData == nil || initData.User.ID == 0 { httpError(w, 401, "unauthorized"); return }
	u, err := s.Repo.UpsertUser(r.Context(), initData.User.ID, initData.User.Username, initData.User.FirstName, initData.User.LastName, initData.User.LanguageCode)
	if err != nil { httpError(w, 500, err.Error()); return }
	shop, err := s.Repo.GetShopByOwner(r.Context(), u.ID)
	if err != nil || shop == nil { httpError(w, 403, "shop_not_found"); return }
	if shop.IsBlocked { httpError(w, 403, "shop_blocked"); return }
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err := s.Repo.MarkPhoneSold(r.Context(), id, shop.ID); err != nil { httpError(w, 500, err.Error()); return }
	writeJSON(w, 200, map[string]any{"ok":true})
}

func (s *Server) handleUpdateMyShopProfile(w http.ResponseWriter, r *http.Request) {
	initData := InitDataFromContext(r.Context())
	if initData == nil || initData.User.ID == 0 { httpError(w, 401, "unauthorized"); return }
	u, err := s.Repo.UpsertUser(r.Context(), initData.User.ID, initData.User.Username, initData.User.FirstName, initData.User.LastName, initData.User.LanguageCode)
	if err != nil { httpError(w, 500, err.Error()); return }
	shop, err := s.Repo.GetShopByOwner(r.Context(), u.ID)
	if err != nil || shop == nil { httpError(w, 403, "shop_not_found"); return }
	if shop.IsBlocked { httpError(w, 403, "shop_blocked"); return }
	var body struct { ShopName, PhoneNumber, Description, WorkingHours, MapURL string }
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil { httpError(w,400,"bad json"); return }
	if strings.TrimSpace(body.ShopName)=="" { body.ShopName = shop.ShopName }
	if err := s.Repo.UpdateShopProfile(r.Context(), shop.ID, body.ShopName, body.PhoneNumber, body.Description, body.WorkingHours, body.MapURL); err != nil { httpError(w,500,err.Error()); return }
	writeJSON(w,200,map[string]any{"ok":true})
}

func (s *Server) handleUpdateMyPhone(w http.ResponseWriter, r *http.Request) {
	initData := InitDataFromContext(r.Context())
	if initData == nil || initData.User.ID == 0 { httpError(w, 401, "unauthorized"); return }
	u, err := s.Repo.UpsertUser(r.Context(), initData.User.ID, initData.User.Username, initData.User.FirstName, initData.User.LastName, initData.User.LanguageCode)
	if err != nil { httpError(w, 500, err.Error()); return }
	shop, err := s.Repo.GetShopByOwner(r.Context(), u.ID)
	if err != nil || shop == nil { httpError(w, 403, "shop_not_found"); return }
	if shop.IsBlocked { httpError(w, 403, "shop_blocked"); return }
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	var body struct {
		Brand string `json:"brand"`; Model string `json:"model"`; StorageGB *int `json:"storage_gb"`; RamGB *int `json:"ram_gb"`; Battery *int `json:"battery_health"`
		Condition string `json:"condition"`; HasBox bool `json:"has_box_docs"`; IMEI *bool `json:"imei_registered"`; PriceUSD float64 `json:"price_usd"`; ImageURL string `json:"image_url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil { httpError(w,400,"bad json"); return }
	if body.Brand=="" || body.Model=="" || body.PriceUSD<=0 { httpError(w,400,"brand,model,price_usd required"); return }
	cond := strings.ToUpper(strings.TrimSpace(body.Condition)); if cond!="NEW" { cond="USED" }
	rate := 12600.0
	if err := s.Repo.UpdatePhoneByOwner(r.Context(), id, shop.ID, body.Brand, body.Model, body.StorageGB, body.RamGB, body.Battery, cond, body.HasBox, body.IMEI, body.PriceUSD, rate, strings.TrimSpace(body.ImageURL)); err != nil { httpError(w,500,err.Error()); return }
	writeJSON(w,200,map[string]any{"ok":true})
}

func (s *Server) handleMyPhonePrice(w http.ResponseWriter, r *http.Request) {
	initData := InitDataFromContext(r.Context())
	if initData == nil || initData.User.ID == 0 { httpError(w, 401, "unauthorized"); return }
	u, err := s.Repo.UpsertUser(r.Context(), initData.User.ID, initData.User.Username, initData.User.FirstName, initData.User.LastName, initData.User.LanguageCode)
	if err != nil { httpError(w, 500, err.Error()); return }
	shop, err := s.Repo.GetShopByOwner(r.Context(), u.ID)
	if err != nil || shop == nil { httpError(w, 403, "shop_not_found"); return }
	if shop.IsBlocked { httpError(w, 403, "shop_blocked"); return }
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	var body struct { PriceUSD float64 `json:"price_usd"` }
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.PriceUSD <= 0 { httpError(w,400,"price_usd required"); return }
	rate := 12600.0
	if err := s.Repo.UpdatePhonePrice(r.Context(), id, shop.ID, body.PriceUSD, body.PriceUSD*rate, rate); err != nil { httpError(w,500,err.Error()); return }
	writeJSON(w,200,map[string]any{"ok":true})
}

func (s *Server) handleMyPhoneDelete(w http.ResponseWriter, r *http.Request) {
	initData := InitDataFromContext(r.Context())
	if initData == nil || initData.User.ID == 0 { httpError(w, 401, "unauthorized"); return }
	u, err := s.Repo.UpsertUser(r.Context(), initData.User.ID, initData.User.Username, initData.User.FirstName, initData.User.LastName, initData.User.LanguageCode)
	if err != nil { httpError(w, 500, err.Error()); return }
	shop, err := s.Repo.GetShopByOwner(r.Context(), u.ID)
	if err != nil || shop == nil { httpError(w, 403, "shop_not_found"); return }
	if shop.IsBlocked { httpError(w, 403, "shop_blocked"); return }
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	// ensure phone belongs to shop
	_, err = s.Repo.Pool.Exec(r.Context(), `DELETE FROM phones WHERE id=$1 AND shop_id=$2`, id, shop.ID)
	if err != nil { httpError(w, 500, err.Error()); return }
	writeJSON(w, 200, map[string]any{"ok":true})
}

func (s *Server) handleMyShopUpload(w http.ResponseWriter, r *http.Request) {
	initData := InitDataFromContext(r.Context())
	if initData == nil || initData.User.ID == 0 { httpError(w, 401, "unauthorized"); return }
	if err := r.ParseMultipartForm(10 << 20); err != nil { httpError(w,400,"bad multipart"); return }
	file, header, err := r.FormFile("image")
	if err != nil { httpError(w,400,"image required"); return }
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, 6<<20))
	if err != nil || len(data) == 0 { httpError(w,400,"read failed"); return }
	filename := header.Filename
	if filename == "" { filename = "upload.jpg" }
	ct := header.Header.Get("Content-Type")
	if ct == "" { ct = "image/jpeg" }
	if !strings.HasPrefix(ct, "image/") { httpError(w,400,"only image allowed"); return }
	id, err := s.Repo.SaveImage(r.Context(), initData.User.ID, filename, ct, data)
	if err != nil { httpError(w,500,err.Error()); return }
	s.Repo.AddAudit(r.Context(), initData.User.ID, "image_upload", "image", id, map[string]any{"filename": filename})
	writeJSON(w, 200, map[string]any{"ok": true, "image_url": fmt.Sprintf("/api/v1/images/%d", id)})
}

func (s *Server) handleImage(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 { httpError(w,400,"bad id"); return }
	im, err := s.Repo.GetImage(r.Context(), id)
	if err != nil { httpError(w,404,"not found"); return }
	w.Header().Set("Content-Type", im.ContentType)
	w.Header().Set("Cache-Control", "public, max-age=86400, stale-while-revalidate=604800")
	w.WriteHeader(200)
	_, _ = w.Write(im.Data)
}
