package telegram

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/zebo-market/zebo-market/internal/domain"
	"github.com/zebo-market/zebo-market/internal/parser"
	"github.com/zebo-market/zebo-market/internal/repository/postgres"
)

type Handler struct {
	Bot       *Client
	Repo      *postgres.Repo
	Parser    *parser.Parser
	Logger    *slog.Logger
	WebAppURL string
	Admins    map[int64]bool
	RateUSD   float64

	mu    sync.Mutex
	state map[int64]sellerState // key: telegram user id
}

type sellerState struct {
	Action  string // "await_price"
	PhoneID int64
	ShopID  int64
	Expires time.Time
}

func NewHandler(bot *Client, repo *postgres.Repo, p *parser.Parser, logger *slog.Logger, webAppURL string, admins []int64, rate float64) *Handler {
	m := map[int64]bool{}
	for _, id := range admins {
		m[id] = true
	}
	return &Handler{Bot: bot, Repo: repo, Parser: p, Logger: logger, WebAppURL: webAppURL, Admins: m, RateUSD: rate, state: map[int64]sellerState{}}
}

func (h *Handler) HandleUpdate(ctx context.Context, u Update) {
	switch {
	case u.ChannelPost != nil:
		h.handleChannelPost(ctx, u.ChannelPost, false)
	case u.EditedChannelPost != nil:
		h.handleChannelPost(ctx, u.EditedChannelPost, true)
	case u.CallbackQuery != nil:
		h.handleCallback(ctx, u.CallbackQuery)
	case u.Message != nil:
		h.handleMessage(ctx, u.Message)
	}
}

func (h *Handler) handleMessage(ctx context.Context, m *Message) {
	if m.From == nil {
		return
	}
	text := strings.TrimSpace(m.Text)
	tgID := m.From.ID

	// seller state (awaiting price)
	h.mu.Lock()
	st, ok := h.state[tgID]
	if ok && time.Now().After(st.Expires) {
		delete(h.state, tgID)
		ok = false
	}
	h.mu.Unlock()

	if ok && st.Action == "await_price" {
		h.handlePriceInput(ctx, m, st)
		return
	}

	switch {
	case text == "/start" || strings.HasPrefix(text, "/start "):
		h.handleStart(ctx, m)
	case text == "/stats":
		h.handleStats(ctx, m)
	case text == "📦 Mening telefonlarim" || text == "/myphones":
		h.handleMyPhones(ctx, m)
	case text == "🔍 Telefon qidirish":
		h.sendSearchButton(ctx, m.Chat.ID)
	case strings.HasPrefix(text, "/sold_"):
		// fallback command
		idStr := strings.TrimPrefix(text, "/sold_")
		id, _ := strconv.ParseInt(idStr, 10, 64)
		h.markSold(ctx, m.Chat.ID, tgID, id)
	default:
		// If message looks like a buyer request
		lower := strings.ToLower(text)
		if strings.HasPrefix(lower, "kerak") || strings.Contains(lower, " kerak") {
			h.handleBuyerRequestText(ctx, m)
			return
		}

		// Seller/admin quick-post: if user owns a shop and message looks like a phone listing, auto-create it.
		if h.tryCreateListingFromMessage(ctx, m) {
			return
		}

		h.sendMainMenu(ctx, m.Chat.ID)
	}
}

func (h *Handler) handleStart(ctx context.Context, m *Message) {
	_, _ = h.Repo.UpsertUser(ctx, m.From.ID, m.From.Username, m.From.FirstName, m.From.LastName, m.From.LanguageCode)
	msg := "👋 <b>Zebo-Market</b>ga xush kelibsiz!\n\n" +
		"Bu bot orqali Jizzax (va tez orada butun O'zbekiston) bozorlaridagi telefon narxlarini bir zumda topasiz.\n\n" +
		"🔎 <b>Qidirish</b> — Mini App orqali qulay filtrlar bilan qidiring.\n" +
		"📢 <b>Sotuvchilar</b> — kanal postingizni botga ulang, telefonlar avtomatik vitrinaga tushadi.\n\n" +
		"Quyidagi menyudan tanlang:"
	_ = h.Bot.SendMessage(ctx, m.Chat.ID, msg, h.mainMenuMarkup())
}

func (h *Handler) mainMenuMarkup() ReplyKeyboardMarkup {
	return ReplyKeyboardMarkup{
		ResizeKeyboard: true,
		Keyboard: [][]KeyboardButton{
			{{Text: "🔍 Telefon qidirish", WebApp: &WebAppInfo{URL: h.WebAppURL}}},
			{{Text: "📦 Mening telefonlarim"}},
		},
	}
}

func (h *Handler) sendMainMenu(ctx context.Context, chatID int64) {
	_ = h.Bot.SendMessage(ctx, chatID, "Menyu:", h.mainMenuMarkup())
}

func (h *Handler) sendSearchButton(ctx context.Context, chatID int64) {
	_ = h.Bot.SendMessage(ctx, chatID, "🔍 Qidirish uchun Mini Appni oching:", InlineKeyboardMarkup{
		InlineKeyboard: [][]InlineKeyboardButton{{{Text: "🔍 Telefon qidirish", WebApp: &WebAppInfo{URL: h.WebAppURL}}}},
	})
}

func (h *Handler) handleStats(ctx context.Context, m *Message) {
	if !h.Admins[m.From.ID] {
		_ = h.Bot.SendMessage(ctx, m.Chat.ID, "Ruxsat yo'q.", nil)
		return
	}
	st, err := h.Repo.Stats(ctx)
	if err != nil {
		_ = h.Bot.SendMessage(ctx, m.Chat.ID, "Xatolik: "+err.Error(), nil)
		return
	}
	var b strings.Builder
	b.WriteString("📊 <b>Zebo-Market Statistikasi</b>\n\n")
	b.WriteString(fmt.Sprintf("🏪 Faol do'konlar: <b>%d</b>\n", st.ActiveShops))
	b.WriteString(fmt.Sprintf("📱 Faol telefonlar: <b>%d</b>\n", st.ActivePhones))
	b.WriteString(fmt.Sprintf("🔎 Bugungi qidiruvlar: <b>%d</b>\n", st.DailySearches))
	b.WriteString(fmt.Sprintf("💰 Bugungi tushum: <b>%.0f so'm</b>\n", st.DailyRevenueUZS))
	if len(st.TopSearchedModels) > 0 {
		b.WriteString("\n🔥 <b>Top qidiruvlar (7 kun):</b>\n")
		for i, m := range st.TopSearchedModels {
			b.WriteString(fmt.Sprintf("%d. %s — %d\n", i+1, m.Model, m.Count))
		}
	}
	_ = h.Bot.SendMessage(ctx, m.Chat.ID, b.String(), nil)
}

func (h *Handler) handleChannelPost(ctx context.Context, m *Message, edited bool) {
	// Only channels/supergroups
	if m.Chat.Type != "channel" && m.Chat.Type != "supergroup" {
		return
	}
	shop, err := h.Repo.GetShopByChannelID(ctx, m.Chat.ID)
	if err != nil {
		h.Logger.Error("lookup shop by channel failed", "err", err)
		return
	}
	if shop == nil {
		// Unknown channel; ignore silently.
		return
	}

	text := m.Text
	if text == "" {
		text = m.Caption
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return
	}

	parsed := h.Parser.Parse(text)
	// require minimum confidence to auto-create
	if parsed.Confidence < 0.45 || (parsed.Brand == "" && parsed.Model == "") || (parsed.PriceUSD == 0 && parsed.PriceUZS == 0) {
		h.Logger.Info("channel post skipped (low confidence)", "chat_id", m.Chat.ID, "msg_id", m.MessageID, "confidence", parsed.Confidence, "text", text)
		return
	}

	// currency conversion
	rate := h.RateUSD
	if rate <= 0 {
		rate = 12600
	}
	priceUSD := parsed.PriceUSD
	priceUZS := parsed.PriceUZS
	if priceUSD > 0 && priceUZS == 0 {
		priceUZS = priceUSD * rate
	}
	if priceUZS > 0 && priceUSD == 0 {
		priceUSD = priceUZS / rate
	}

	var storage, ram, battery *int
	if parsed.StorageGB > 0 {
		storage = &parsed.StorageGB
	}
	if parsed.RAMGB > 0 {
		ram = &parsed.RAMGB
	}
	if parsed.BatteryHealth != nil {
		battery = parsed.BatteryHealth
	}
	var pUSD, pUZS, ex *float64
	if priceUSD > 0 {
		pUSD = &priceUSD
	}
	if priceUZS > 0 {
		pUZS = &priceUZS
	}
	if rate > 0 {
		ex = &rate
	}

	// collect photo file_id (largest)
	var images []string
	if len(m.Photo) > 0 {
		images = []string{m.Photo[len(m.Photo)-1].FileID}
	}

	channelID := m.Chat.ID
	msgID := m.MessageID
	_, err = h.Repo.UpsertPhoneFromChannel(ctx, postgres.UpsertPhoneParams{
		ShopID: shop.ID, MallID: shop.MallID,
		SourceChannelID: &channelID, SourceMessageID: &msgID,
		RawText: text,
		Brand:   parsed.Brand, Model: parsed.Model, ModelCanonical: parsed.ModelCanonical,
		StorageGB: storage, RAMGB: ram,
		Condition:     domain.PhoneCondition(parsed.Condition),
		BatteryHealth: battery, HasBoxDocs: parsed.HasBoxDocs, IMEIRegistered: parsed.IMEIRegistered,
		PriceUSD: pUSD, PriceUZS: pUZS, ExchangeRate: ex,
		ImageFileIDs: images,
	})
	if err != nil {
		h.Logger.Error("upsert phone from channel failed", "err", err, "shop_id", shop.ID)
		return
	}
	action := "qo'shildi"
	if edited {
		action = "yangilandi"
	}
	h.Logger.Info("phone parsed from channel", "shop_id", shop.ID, "msg_id", m.MessageID, "model", parsed.Model, "action", action)

	// Notify shop owner (best effort)
	owner, _ := h.Repo.GetShopByID(ctx, shop.ID)
	if owner != nil {
		// find owner telegram id
		var ownerTgID int64
		_ = h.Repo.Pool.QueryRow(ctx, `SELECT u.telegram_id FROM users u WHERE u.id=$1`, owner.OwnerUserID).Scan(&ownerTgID)
		if ownerTgID != 0 {
			priceStr := ""
			if priceUSD > 0 {
				priceStr = fmt.Sprintf("%.0f$", priceUSD)
			}
			if priceUZS > 0 {
				priceStr += fmt.Sprintf(" (%.0f so'm)", priceUZS)
			}
			_ = h.Bot.SendMessage(ctx, ownerTgID, fmt.Sprintf("✅ <b>Avto-qo'shildi:</b> %s %s %s\n%s\n\nKanal postingizdan avtomatik olindi.", parsed.Brand, parsed.Model, storageStr(storage), priceStr), nil)
		}
	}
}

func (h *Handler) handleMyPhones(ctx context.Context, m *Message) {
	u, err := h.Repo.GetUserByTelegramID(ctx, m.From.ID)
	if err != nil || u == nil {
		_ = h.Bot.SendMessage(ctx, m.Chat.ID, "Avval /start bosing.", nil)
		return
	}
	shop, err := h.Repo.GetShopByOwner(ctx, u.ID)
	if err != nil || shop == nil {
		_ = h.Bot.SendMessage(ctx, m.Chat.ID, "Sizda hali do'kon yo'q. Do'kon ulash uchun admin bilan bog'laning.", nil)
		return
	}
	phones, err := h.Repo.ListShopPhones(ctx, shop.ID, 20)
	if err != nil {
		_ = h.Bot.SendMessage(ctx, m.Chat.ID, "Xatolik: "+err.Error(), nil)
		return
	}
	if len(phones) == 0 {
		_ = h.Bot.SendMessage(ctx, m.Chat.ID, "📦 Hozircha telefonlar yo'q. Kanalga posting qiling — avtomatik qo'shiladi.", nil)
		return
	}
	for _, p := range phones {
		title := fmt.Sprintf("<b>%s %s</b>", p.Brand, p.Model)
		if p.StorageGB != nil {
			title += fmt.Sprintf(" %dGB", *p.StorageGB)
		}
		if p.PriceUZS != nil {
			title += fmt.Sprintf("\n💰 %.0f so'm", *p.PriceUZS)
		}
		if p.PriceUSD != nil {
			title += fmt.Sprintf(" (%.0f$)", *p.PriceUSD)
		}
		status := "🟢 Aktiv"
		if p.Status == domain.ListingSold {
			status = "✅ Sotildi"
		}
		title += "\nHolat: " + status
		kb := InlineKeyboardMarkup{InlineKeyboard: [][]InlineKeyboardButton{
			{{Text: "✅ Sotildi", CallbackData: fmt.Sprintf("sold:%d", p.ID)}, {Text: "✏️ Narx", CallbackData: fmt.Sprintf("price:%d", p.ID)}},
			{{Text: "🚀 TOPga chiqarish (24 soat)", CallbackData: fmt.Sprintf("vip:%d", p.ID)}},
		}}
		_ = h.Bot.SendMessage(ctx, m.Chat.ID, title, kb)
	}
}

func (h *Handler) handleCallback(ctx context.Context, cb *CallbackQuery) {
	data := cb.Data
	switch {
	case strings.HasPrefix(data, "sold:"):
		id, _ := strconv.ParseInt(strings.TrimPrefix(data, "sold:"), 10, 64)
		h.markSoldCallback(ctx, cb, id)
	case strings.HasPrefix(data, "price:"):
		id, _ := strconv.ParseInt(strings.TrimPrefix(data, "price:"), 10, 64)
		h.askNewPrice(ctx, cb, id)
	case strings.HasPrefix(data, "vip:"):
		id, _ := strconv.ParseInt(strings.TrimPrefix(data, "vip:"), 10, 64)
		h.handleVIP(ctx, cb, id)
	default:
		_ = h.Bot.AnswerCallback(ctx, cb.ID, "Noma'lum amal")
	}
}

func (h *Handler) markSoldCallback(ctx context.Context, cb *CallbackQuery, phoneID int64) {
	u, err := h.Repo.GetUserByTelegramID(ctx, cb.From.ID)
	if err != nil || u == nil {
		_ = h.Bot.AnswerCallback(ctx, cb.ID, "Avval /start")
		return
	}
	shop, err := h.Repo.GetShopByOwner(ctx, u.ID)
	if err != nil || shop == nil {
		_ = h.Bot.AnswerCallback(ctx, cb.ID, "Do'kon topilmadi")
		return
	}
	if err := h.Repo.MarkPhoneSold(ctx, phoneID, shop.ID); err != nil {
		_ = h.Bot.AnswerCallback(ctx, cb.ID, "Xatolik: "+err.Error())
		return
	}
	_ = h.Bot.AnswerCallback(ctx, cb.ID, "✅ Sotildi deb belgilandi")
	if cb.Message != nil {
		_ = h.Bot.EditMessageText(ctx, cb.Message.Chat.ID, cb.Message.MessageID, cb.Message.Text+"\n\n✅ <b>SOTILDI</b>", nil)
	}
}

func (h *Handler) markSold(ctx context.Context, chatID int64, tgID int64, phoneID int64) {
	u, err := h.Repo.GetUserByTelegramID(ctx, tgID)
	if err != nil || u == nil {
		return
	}
	shop, err := h.Repo.GetShopByOwner(ctx, u.ID)
	if err != nil || shop == nil {
		return
	}
	_ = h.Repo.MarkPhoneSold(ctx, phoneID, shop.ID)
	_ = h.Bot.SendMessage(ctx, chatID, "✅ Telefon sotildi deb belgilandi.", nil)
}

func (h *Handler) askNewPrice(ctx context.Context, cb *CallbackQuery, phoneID int64) {
	u, err := h.Repo.GetUserByTelegramID(ctx, cb.From.ID)
	if err != nil || u == nil {
		_ = h.Bot.AnswerCallback(ctx, cb.ID, "Avval /start")
		return
	}
	shop, err := h.Repo.GetShopByOwner(ctx, u.ID)
	if err != nil || shop == nil {
		_ = h.Bot.AnswerCallback(ctx, cb.ID, "Do'kon topilmadi")
		return
	}

	h.mu.Lock()
	h.state[cb.From.ID] = sellerState{Action: "await_price", PhoneID: phoneID, ShopID: shop.ID, Expires: time.Now().Add(5 * time.Minute)}
	h.mu.Unlock()
	_ = h.Bot.AnswerCallback(ctx, cb.ID, "Yangi narxni yuboring")
	_ = h.Bot.SendMessage(ctx, cb.From.ID, fmt.Sprintf("✏️ Telefon #%d uchun yangi narxni yuboring.\nMasalan: <code>650</code> (USD) yoki <code>8200000</code> (so'm)", phoneID), nil)
}

func (h *Handler) handlePriceInput(ctx context.Context, m *Message, st sellerState) {
	h.mu.Lock()
	delete(h.state, m.From.ID)
	h.mu.Unlock()

	raw := strings.ReplaceAll(strings.TrimSpace(m.Text), " ", "")
	raw = strings.ReplaceAll(raw, ",", "")
	val, err := strconv.ParseFloat(raw, 64)
	if err != nil || val <= 0 {
		_ = h.Bot.SendMessage(ctx, m.Chat.ID, "Narx noto'g'ri. Raqam yuboring, masalan 650 yoki 8200000.", nil)
		return
	}
	rate := h.RateUSD
	if rate <= 0 {
		rate = 12600
	}
	var usd, uzs float64
	if val > 100000 { // treat as UZS
		uzs = val
		usd = uzs / rate
	} else {
		usd = val
		uzs = usd * rate
	}
	if err := h.Repo.UpdatePhonePrice(ctx, st.PhoneID, st.ShopID, usd, uzs, rate); err != nil {
		_ = h.Bot.SendMessage(ctx, m.Chat.ID, "Xatolik: "+err.Error(), nil)
		return
	}
	_ = h.Bot.SendMessage(ctx, m.Chat.ID, fmt.Sprintf("✅ Narx yangilandi: %.0f$ (%.0f so'm)", usd, uzs), nil)
}

func (h *Handler) handleVIP(ctx context.Context, cb *CallbackQuery, phoneID int64) {
	// In production: create payment and return Payme/Click link.
	// Here we create a pending payment record and give instructions.
	u, err := h.Repo.GetUserByTelegramID(ctx, cb.From.ID)
	if err != nil || u == nil {
		_ = h.Bot.AnswerCallback(ctx, cb.ID, "Avval /start")
		return
	}
	shop, err := h.Repo.GetShopByOwner(ctx, u.ID)
	if err != nil || shop == nil {
		_ = h.Bot.AnswerCallback(ctx, cb.ID, "Do'kon topilmadi")
		return
	}

	amountTiyin := int64(10000 * 100) // 10,000 so'm
	idKey := fmt.Sprintf("vip:%d:%d:%d", shop.ID, phoneID, time.Now().Unix())
	payID, err := h.Repo.CreatePayment(ctx, domain.Payment{
		Provider: domain.ProviderPayme, IdempotencyKey: idKey,
		ShopID: shop.ID, UserID: u.ID, Purpose: domain.PurposeVIPBoost, PhoneID: &phoneID,
		AmountTiyin: amountTiyin, Status: domain.PaymentPending,
	})
	if err != nil {
		_ = h.Bot.AnswerCallback(ctx, cb.ID, "Xatolik: "+err.Error())
		return
	}
	_ = h.Bot.AnswerCallback(ctx, cb.ID, "To'lov yaratilmoqda...")
	// Real Payme checkout link format: https://checkout.paycom.uz/{base64(m=MERCHANT_ID;ac.payment_id=ID;a=AMOUNT)}
	// We show a safe instruction; actual merchant id comes from config in production.
	msg := fmt.Sprintf("🚀 <b>TOPga chiqarish (24 soat)</b>\n\nTelefon #%d\nSumma: <b>10 000 so'm</b>\nTo'lov ID: <code>%d</code>\n\nPayme/Click orqali to'lovni amalga oshiring. To'lov tasdiqlangach telefon avtomatik TOPga chiqadi.", phoneID, payID)
	_ = h.Bot.SendMessage(ctx, cb.From.ID, msg, nil)
}

func (h *Handler) handleBuyerRequestText(ctx context.Context, m *Message) {
	// Simple MVP: parse free-text request and store it.
	parsed := h.Parser.Parse(m.Text)
	u, err := h.Repo.UpsertUser(ctx, m.From.ID, m.From.Username, m.From.FirstName, m.From.LastName, m.From.LanguageCode)
	if err != nil {
		return
	}
	var storage *int
	if parsed.StorageGB > 0 {
		storage = &parsed.StorageGB
	}
	var cond *string
	c := string(parsed.Condition)
	if parsed.Brand != "" || parsed.Model != "" {
		cond = &c
	}
	var reqID int64
	err = h.Repo.Pool.QueryRow(ctx, `INSERT INTO buyer_requests (buyer_user_id, brand, model, storage_gb, condition, budget_text, notes, status)
		VALUES ($1,$2,$3,$4,$5,$6,$7,'OPEN') RETURNING id`,
		u.ID, parsed.Brand, parsed.Model, storage, cond, m.Text, "telegram_text").Scan(&reqID)
	if err != nil {
		_ = h.Bot.SendMessage(ctx, m.Chat.ID, "Xatolik: "+err.Error(), nil)
		return
	}
	_ = h.Bot.SendMessage(ctx, m.Chat.ID, fmt.Sprintf("✅ So'rovingiz qabul qilindi (#%d).\n\nSotuvchilar tez orada narx taklif qilishadi. Sizga xabar yuboramiz.", reqID), nil)
	// In production: trigger tiered dispatch worker here (Redis delayed jobs).
}

func (h *Handler) tryCreateListingFromMessage(ctx context.Context, m *Message) bool {
	if m.From == nil || m.Chat.Type != "private" {
		return false
	}
	text := strings.TrimSpace(m.Text)
	if text == "" {
		text = strings.TrimSpace(m.Caption)
	}
	if text == "" || len(text) < 8 {
		return false
	}

	u, err := h.Repo.GetUserByTelegramID(ctx, m.From.ID)
	if err != nil || u == nil {
		// auto-register user
		u, err = h.Repo.UpsertUser(ctx, m.From.ID, m.From.Username, m.From.FirstName, m.From.LastName, m.From.LanguageCode)
		if err != nil {
			return false
		}
	}
	shop, err := h.Repo.GetShopByOwner(ctx, u.ID)
	if err != nil || shop == nil {
		return false
	}

	parsed := h.Parser.Parse(text)
	if parsed.Confidence < 0.55 || (parsed.Brand == "" && parsed.Model == "") || (parsed.PriceUSD == 0 && parsed.PriceUZS == 0) {
		return false
	}

	rate := h.RateUSD
	if rate <= 0 { rate = 12600 }
	priceUSD := parsed.PriceUSD
	priceUZS := parsed.PriceUZS
	if priceUSD > 0 && priceUZS == 0 { priceUZS = priceUSD * rate }
	if priceUZS > 0 && priceUSD == 0 { priceUSD = priceUZS / rate }

	var storage, ram, battery *int
	if parsed.StorageGB > 0 { storage = &parsed.StorageGB }
	if parsed.RAMGB > 0 { ram = &parsed.RAMGB }
	if parsed.BatteryHealth != nil { battery = parsed.BatteryHealth }
	var pUSD, pUZS, ex *float64
	if priceUSD > 0 { pUSD = &priceUSD }
	if priceUZS > 0 { pUZS = &priceUZS }
	if rate > 0 { ex = &rate }

	// collect photo
	var images []string
	if len(m.Photo) > 0 {
		images = []string{m.Photo[len(m.Photo)-1].FileID}
	}

	phone, err := h.Repo.UpsertPhoneFromChannel(ctx, postgres.UpsertPhoneParams{
		ShopID: shop.ID, MallID: shop.MallID,
		RawText: text,
		Brand: parsed.Brand, Model: parsed.Model, ModelCanonical: parsed.ModelCanonical,
		StorageGB: storage, RAMGB: ram,
		Condition: domain.PhoneCondition(parsed.Condition),
		BatteryHealth: battery, HasBoxDocs: parsed.HasBoxDocs, IMEIRegistered: parsed.IMEIRegistered,
		PriceUSD: pUSD, PriceUZS: pUZS, ExchangeRate: ex,
		ImageFileIDs: images,
	})
	if err != nil {
		h.Logger.Error("manual listing create failed", "err", err)
		_ = h.Bot.SendMessage(ctx, m.Chat.ID, "Xatolik: e'lon saqlanmadi. "+err.Error(), nil)
		return true
	}

	priceStr := ""
	if priceUSD > 0 { priceStr = fmt.Sprintf("%.0f$", priceUSD) }
	if priceUZS > 0 { priceStr += fmt.Sprintf(" (%.0f so'm)", priceUZS) }
	st := ""
	if storage != nil { st = fmt.Sprintf(" %dGB", *storage) }
	_ = h.Bot.SendMessage(ctx, m.Chat.ID, fmt.Sprintf("✅ <b>E'lon qo'shildi!</b>\n\n📱 %s %s%s\n💰 %s\n🏪 %s (%s-do'kon)\n\nSaytda ko'rinadi. /myphones orqali boshqarishingiz mumkin.", parsed.Brand, parsed.Model, st, priceStr, shop.ShopName, shop.ShopNumber), h.mainMenuMarkup())
	_ = phone
	return true
}

func storageStr(p *int) string {
	if p == nil || *p == 0 {
		return ""
	}
	return fmt.Sprintf("%dGB", *p)
}
