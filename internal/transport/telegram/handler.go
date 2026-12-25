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
	case text == "/admin" || text == "/helpadmin":
		h.handleAdminHelp(ctx, m)
	case text == "/stats":
		h.handleStats(ctx, m)
	 case text == "/shops" || strings.HasPrefix(text, "/shops"):
	 	h.handleAdminShops(ctx, m)
	case strings.HasPrefix(text, "/addshop"):
		h.handleAdminAddShop(ctx, m)
	case strings.HasPrefix(text, "/setowner"):
		h.handleAdminSetOwner(ctx, m)
	case strings.HasPrefix(text, "/rename "):
		h.handleAdminShopField(ctx, m, "name")
	case strings.HasPrefix(text, "/setdesc "):
		h.handleAdminShopField(ctx, m, "description")
	case strings.HasPrefix(text, "/sethours "):
		h.handleAdminShopField(ctx, m, "working_hours")
	case strings.HasPrefix(text, "/setmap "):
		h.handleAdminShopField(ctx, m, "map_url")
	case strings.HasPrefix(text, "/setphone "):
		h.handleAdminShopField(ctx, m, "phone_number")
	case strings.HasPrefix(text, "/delphone "):
		h.handleAdminDeletePhone(ctx, m)
	case strings.HasPrefix(text, "/vip "):
		h.handleAdminVIP(ctx, m)
	case strings.HasPrefix(text, "/sold "):
		h.handleAdminSold(ctx, m)
	case strings.HasPrefix(text, "/price "):
		h.handleAdminPrice(ctx, m)
	case strings.HasPrefix(text, "/extend "):
		h.handleAdminExtend(ctx, m)
	case strings.HasPrefix(text, "/shop "):
		h.handleAdminShopDetail(ctx, m)
	case text == "/phones":
		h.handleAdminRecentPhones(ctx, m)
	case strings.HasPrefix(text, "/blockshop "):
		h.handleAdminBlockShop(ctx, m, true)
	case strings.HasPrefix(text, "/unblockshop "):
		h.handleAdminBlockShop(ctx, m, false)
	case strings.HasPrefix(text, "/featureshop "):
		h.handleAdminFeatureShop(ctx, m, true)
	case strings.HasPrefix(text, "/unfeatureshop "):
		h.handleAdminFeatureShop(ctx, m, false)
	case strings.HasPrefix(text, "/delshop "):
		h.handleAdminDeleteShop(ctx, m)
	case strings.HasPrefix(text, "/featurephone "):
		h.handleAdminFeaturePhone(ctx, m, true)
	case strings.HasPrefix(text, "/unfeaturephone "):
		h.handleAdminFeaturePhone(ctx, m, false)
	case strings.HasPrefix(text, "/discount "):
		h.handleAdminDiscount(ctx, m)
	case strings.HasPrefix(text, "/promo "):
		h.handleAdminAddPromo(ctx, m)
	case text == "/promos":
		h.handleAdminPromos(ctx, m)
	case strings.HasPrefix(text, "/delpromo "):
		h.handleAdminDelPromo(ctx, m)
	 case strings.HasPrefix(text, "/banner "):
	 	h.handleAdminBanner(ctx, m)
	 case strings.HasPrefix(text, "/setticker "):
	 	h.handleAdminSetTicker(ctx, m)
	case text == "📦 Mening telefonlarim" || text == "📦 Mening e'lonlarim" || text == "/myphones":
		h.handleMyPhones(ctx, m)
	case text == "🔍 Telefon qidirish" || text == "📱 Marketni ochish":
		h.sendSearchButton(ctx, m.Chat.ID)
	case text == "ℹ️ Yordam":
		h.handleStart(ctx, m)
	case strings.HasPrefix(text, "/sold_"):
		idStr := strings.TrimPrefix(text, "/sold_")
		id, _ := strconv.ParseInt(idStr, 10, 64)
		h.markSold(ctx, m.Chat.ID, tgID, id)
	default:
		lower := strings.ToLower(text)
		if strings.HasPrefix(lower, "kerak") || strings.Contains(lower, " kerak") {
			h.handleBuyerRequestText(ctx, m)
			return
		}
		if h.tryCreateListingFromMessage(ctx, m) {
			return
		}
		h.sendMainMenu(ctx, m.Chat.ID)
	}
}

func (h *Handler) handleStart(ctx context.Context, m *Message) {
	_, _ = h.Repo.UpsertUser(ctx, m.From.ID, m.From.Username, m.From.FirstName, m.From.LastName, m.From.LanguageCode)
	name := ""
	if m.From != nil && strings.TrimSpace(m.From.FirstName) != "" { name = ", " + m.From.FirstName }
	msg := "✨ <b>Zebo Market</b>ga xush kelibsiz" + name + "!\n\n" +
		"Jizzaxdagi telefon narxlari va do‘konlar — bitta joyda.\n\n" +
		"📱 <b>Telefon qidirish</b> — Mini App’da qulay filtrlar\n" +
		"🏪 <b>Do‘konlar</b> — narxlar, kontakt, joylashuv\n" +
		"➕ <b>E’lon qo‘shish</b> — do‘kon egasi botga matn yuboradi\n\n" +
		"<i>Masalan:</i> <code>iPhone 13 128GB 350$</code>\n\n" +
		"Pastdagi tugma orqali boshlang 👇"
	_ = h.Bot.SendMessage(ctx, m.Chat.ID, msg, h.mainMenuMarkup())
}

func (h *Handler) mainMenuMarkup() ReplyKeyboardMarkup {
	return ReplyKeyboardMarkup{
		ResizeKeyboard: true,
		Keyboard: [][]KeyboardButton{
			{{Text: "📱 Marketni ochish", WebApp: &WebAppInfo{URL: h.WebAppURL}}},
			{{Text: "📦 Mening e'lonlarim"}, {Text: "ℹ️ Yordam"}},
		},
	}
}

func (h *Handler) sendMainMenu(ctx context.Context, chatID int64) {
	_ = h.Bot.SendMessage(ctx, chatID, "Quyidagi menyudan tanlang:", h.mainMenuMarkup())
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
	if shop.IsBlocked {
		h.Logger.Info("blocked shop channel post ignored", "shop_id", shop.ID)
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
	case strings.HasPrefix(data, "order_accept:"):
		id, _ := strconv.ParseInt(strings.TrimPrefix(data, "order_accept:"), 10, 64)
		h.handleOrderDecision(ctx, cb, id, "ACCEPTED")
	case strings.HasPrefix(data, "order_reject:"):
		id, _ := strconv.ParseInt(strings.TrimPrefix(data, "order_reject:"), 10, 64)
		h.handleOrderDecision(ctx, cb, id, "REJECTED")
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
	if shop.IsBlocked { _ = h.Bot.AnswerCallback(ctx, cb.ID, "Do'kon bloklangan"); return }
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
	if shop.IsBlocked { _ = h.Bot.AnswerCallback(ctx, cb.ID, "Do'kon bloklangan"); return }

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

func (h *Handler) handleOrderDecision(ctx context.Context, cb *CallbackQuery, orderID int64, status string) {
	u, err := h.Repo.GetUserByTelegramID(ctx, cb.From.ID)
	if err != nil || u == nil { _ = h.Bot.AnswerCallback(ctx, cb.ID, "Avval /start"); return }
	shop, err := h.Repo.GetShopByOwner(ctx, u.ID)
	if err != nil || shop == nil { _ = h.Bot.AnswerCallback(ctx, cb.ID, "Do'kon topilmadi"); return }
	order, err := h.Repo.GetOrderByID(ctx, orderID)
	if err != nil || order == nil || order.ShopID != shop.ID { _ = h.Bot.AnswerCallback(ctx, cb.ID, "Buyurtma topilmadi"); return }
	if err := h.Repo.UpdateOrderStatus(ctx, orderID, shop.ID, status); err != nil { _ = h.Bot.AnswerCallback(ctx, cb.ID, "Xatolik"); return }
	label := "✅ Qabul qilindi"
	if status == "REJECTED" { label = "❌ Bekor qilindi" }
	_ = h.Bot.AnswerCallback(ctx, cb.ID, label)
	if cb.Message != nil {
		_ = h.Bot.EditMessageText(ctx, cb.Message.Chat.ID, cb.Message.MessageID, cb.Message.Text+"\n\n"+label, nil)
	}
	// notify buyer if tg id known
	if order.BuyerTgID != 0 {
		msg := fmt.Sprintf("%s\n\nBuyurtma #%d holati: %s", label, order.ID, status)
		_ = h.Bot.SendMessage(ctx, order.BuyerTgID, msg, nil)
	}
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
	if shop.IsBlocked {
		_ = h.Bot.SendMessage(ctx, m.Chat.ID, "⛔️ Do'koningiz bloklangan. Admin bilan bog'laning.", nil)
		return true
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

func (h *Handler) adminOnly(m *Message) bool {
	if m.From == nil || !h.Admins[m.From.ID] {
		_ = h.Bot.SendMessage(context.Background(), m.Chat.ID, "Ruxsat yo'q. Faqat admin.", nil)
		return false
	}
	return true
}

func (h *Handler) handleAdminHelp(ctx context.Context, m *Message) {
	if !h.adminOnly(m) { return }
	msg := "🛠 <b>Admin komandalar</b>\n\n" +
		"/stats — statistika\n" +
		"/shops — do'konlar ro'yxati\n" +
		"/shop <id> — do'kon ma'lumoti + telefonlar\n" +
		"/addshop <mall_id>|<raqam>|<nom>|<tel>|<owner_tg_id> — yangi do'kon\n" +
		"/setowner <shop_id> <telegram_id> — do'kon egasi\n" +
		"/rename <shop_id> <nom>\n" +
		"/setdesc <shop_id> <tavsif>\n" +
		"/sethours <shop_id> <09:00-21:00>\n" +
		"/setmap <shop_id> <https://...>\n" +
		"/setphone <shop_id> <+998...>\n" +
		"/extend <shop_id> <kun> — obuna uzaytirish\n" +
		"/phones — oxirgi telefonlar\n" +
		"/sold <phone_id> — sotildi\n" +
		"/delphone <phone_id> — o'chirish\n" +
		"/vip <phone_id> <kun> — VIP qilish\n" +
		"/price <phone_id> <usd> — narx o'zgartirish\n" +
		"/blockshop <id> / /unblockshop <id>\n" +
		"/featureshop <id> / /unfeatureshop <id>\n" +
		"/delshop <id>\n" +
		"/featurephone <id> / /unfeaturephone <id>\n" +
		"/discount <phone_id> <foiz>\n" +
		"/promo <shop_id|0> <kun> <matn> — ticker/chegirma\n" +
		"/promos — promo ro'yxati\n" +
		"/delpromo <id>\n" +
		"/banner <matn> — sayt banner\n\n" +
		"E'lon qo'shish: do'kon egasi botga shunchaki telefon matnini yuboradi (masalan: iPhone 15 Pro 256GB 1100$)."
	_ = h.Bot.SendMessage(ctx, m.Chat.ID, msg, nil)
}

func (h *Handler) handleAdminShops(ctx context.Context, m *Message) {
	if !h.adminOnly(m) { return }
	shops, err := h.Repo.ListAllShops(ctx)
	if err != nil { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Xatolik: "+err.Error(), nil); return }
	var b strings.Builder
	b.WriteString("🏪 <b>Do'konlar</b>\n\n")
	for _, s := range shops {
		b.WriteString(fmt.Sprintf("#%d %s (mall:%d, №%s) 📱%d %s\n", s.ID, s.ShopName, s.MallID, s.ShopNumber, s.ActiveListings, s.PhoneNumber))
	}
	if len(shops) == 0 { b.WriteString("Do'konlar yo'q") }
	_ = h.Bot.SendMessage(ctx, m.Chat.ID, b.String(), nil)
}

func (h *Handler) handleAdminAddShop(ctx context.Context, m *Message) {
	if !h.adminOnly(m) { return }
	// /addshop mall_id|shop_number|name|phone|owner_tg_id
	raw := strings.TrimSpace(strings.TrimPrefix(m.Text, "/addshop"))
	parts := strings.Split(raw, "|")
	if len(parts) < 4 {
		_ = h.Bot.SendMessage(ctx, m.Chat.ID, "Format: /addshop mall_id|shop_number|nom|telefon|owner_tg_id\nMisol: /addshop 1|15|Ali Telefon|+998901234567|123456789", nil)
		return
	}
	mallID, _ := strconv.ParseInt(strings.TrimSpace(parts[0]), 10, 64)
	shopNo := strings.TrimSpace(parts[1])
	name := strings.TrimSpace(parts[2])
	phone := strings.TrimSpace(parts[3])
	var owner int64
	if len(parts) >= 5 { owner, _ = strconv.ParseInt(strings.TrimSpace(parts[4]), 10, 64) }
	if mallID == 0 || shopNo == "" || name == "" { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "mall_id, shop_number, nom kerak", nil); return }
	s, err := h.Repo.CreateShop(ctx, mallID, shopNo, name, phone, owner)
	if err != nil { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Xatolik: "+err.Error(), nil); return }
	_ = h.Bot.SendMessage(ctx, m.Chat.ID, fmt.Sprintf("✅ Do'kon yaratildi: #%d %s (№%s)", s.ID, s.ShopName, s.ShopNumber), nil)
}

func (h *Handler) handleAdminSetOwner(ctx context.Context, m *Message) {
	if !h.adminOnly(m) { return }
	parts := strings.Fields(m.Text)
	if len(parts) != 3 { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Format: /setowner <shop_id> <telegram_id>", nil); return }
	shopID, _ := strconv.ParseInt(parts[1], 10, 64)
	tg, _ := strconv.ParseInt(parts[2], 10, 64)
	if err := h.Repo.SetShopOwner(ctx, shopID, tg); err != nil { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Xatolik: "+err.Error(), nil); return }
	_ = h.Bot.SendMessage(ctx, m.Chat.ID, "✅ Owner yangilandi", nil)
}

func (h *Handler) handleAdminShopField(ctx context.Context, m *Message, field string) {
	if !h.adminOnly(m) { return }
	parts := strings.SplitN(strings.TrimSpace(m.Text), " ", 3)
	if len(parts) < 3 { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Format: /cmd <shop_id> <qiymat>", nil); return }
	shopID, _ := strconv.ParseInt(parts[1], 10, 64)
	val := strings.TrimSpace(parts[2])
	fieldMap := map[string]string{"name":"shop_name","description":"description","phone_number":"phone_number","map_url":"map_url","working_hours":"working_hours","cover_url":"cover_url"}
	col := fieldMap[field]; if col == "" { col = field }
	if err := h.Repo.UpdateShopField(ctx, shopID, col, val); err != nil { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Xatolik: "+err.Error(), nil); return }
	_ = h.Bot.SendMessage(ctx, m.Chat.ID, "✅ Yangilandi", nil)
}

func (h *Handler) handleAdminDeletePhone(ctx context.Context, m *Message) {
	if !h.adminOnly(m) { return }
	parts := strings.Fields(m.Text)
	if len(parts) != 2 { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Format: /delphone <phone_id>", nil); return }
	id, _ := strconv.ParseInt(parts[1], 10, 64)
	if err := h.Repo.DeletePhone(ctx, id); err != nil { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Xatolik: "+err.Error(), nil); return }
	_ = h.Bot.SendMessage(ctx, m.Chat.ID, "✅ Telefon o'chirildi", nil)
}

func (h *Handler) handleAdminVIP(ctx context.Context, m *Message) {
	if !h.adminOnly(m) { return }
	parts := strings.Fields(m.Text)
	if len(parts) != 3 { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Format: /vip <phone_id> <kun>", nil); return }
	id, _ := strconv.ParseInt(parts[1], 10, 64)
	days, _ := strconv.Atoi(parts[2])
	if err := h.Repo.SetPhoneVIP(ctx, id, days); err != nil { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Xatolik: "+err.Error(), nil); return }
	_ = h.Bot.SendMessage(ctx, m.Chat.ID, "✅ VIP berildi", nil)
}

func (h *Handler) handleAdminSold(ctx context.Context, m *Message) {
	if !h.adminOnly(m) { return }
	parts := strings.Fields(m.Text)
	if len(parts) != 2 { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Format: /sold <phone_id>", nil); return }
	id, _ := strconv.ParseInt(parts[1], 10, 64)
	if err := h.Repo.AdminSetPhoneSold(ctx, id); err != nil { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Xatolik: "+err.Error(), nil); return }
	_ = h.Bot.SendMessage(ctx, m.Chat.ID, "✅ Sotildi deb belgilandi", nil)
}

func (h *Handler) handleAdminPrice(ctx context.Context, m *Message) {
	if !h.adminOnly(m) { return }
	parts := strings.Fields(m.Text)
	if len(parts) != 3 { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Format: /price <phone_id> <usd>", nil); return }
	id, _ := strconv.ParseInt(parts[1], 10, 64)
	usd, _ := strconv.ParseFloat(parts[2], 64)
	if err := h.Repo.SetPhonePriceAdmin(ctx, id, usd, h.RateUSD); err != nil { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Xatolik: "+err.Error(), nil); return }
	_ = h.Bot.SendMessage(ctx, m.Chat.ID, "✅ Narx yangilandi", nil)
}

func (h *Handler) handleAdminExtend(ctx context.Context, m *Message) {
	if !h.adminOnly(m) { return }
	parts := strings.Fields(m.Text)
	if len(parts) != 3 { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Format: /extend <shop_id> <kun>", nil); return }
	shopID, _ := strconv.ParseInt(parts[1], 10, 64)
	days, _ := strconv.Atoi(parts[2])
	if err := h.Repo.ExtendSubscription(ctx, shopID, days); err != nil { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Xatolik: "+err.Error(), nil); return }
	_ = h.Bot.SendMessage(ctx, m.Chat.ID, "✅ Obuna uzaytirildi", nil)
}

func (h *Handler) handleAdminShopDetail(ctx context.Context, m *Message) {
	if !h.adminOnly(m) { return }
	parts := strings.Fields(m.Text)
	if len(parts) != 2 { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Format: /shop <shop_id>", nil); return }
	id, _ := strconv.ParseInt(parts[1], 10, 64)
	s, err := h.Repo.GetShopByID(ctx, id)
	if err != nil || s == nil { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Topilmadi", nil); return }
	phones, _ := h.Repo.ListShopPhones(ctx, id, 20)
	var b strings.Builder
	b.WriteString(fmt.Sprintf("🏪 <b>%s</b> (#%d)\nMall: %s\nTel: %s\nIsh vaqti: %s\nMap: %s\n\n", s.ShopName, s.ID, s.MallName, s.PhoneNumber, s.WorkingHours, s.MapURL))
	for _, p := range phones {
		gb := 0
		if p.StorageGB != nil { gb = *p.StorageGB }
		price := 0.0
		if p.PriceUSD != nil { price = *p.PriceUSD }
		b.WriteString(fmt.Sprintf("• #%d %s %s %dGB — $%.0f (%s)\n", p.ID, p.Brand, p.Model, gb, price, p.Status))
	}
	_ = h.Bot.SendMessage(ctx, m.Chat.ID, b.String(), nil)
}

func (h *Handler) handleAdminRecentPhones(ctx context.Context, m *Message) {
	if !h.adminOnly(m) { return }
	items, err := h.Repo.ListRecentPhones(ctx, 20)
	if err != nil { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Xatolik: "+err.Error(), nil); return }
	var b strings.Builder
	b.WriteString("📱 <b>Oxirgi telefonlar</b>\n\n")
	for _, p := range items {
		price := 0.0
		if p.PriceUSD != nil { price = *p.PriceUSD }
		b.WriteString(fmt.Sprintf("#%d %s %s — $%.0f | %s | %s\n", p.ID, p.Brand, p.Model, price, p.ShopName, p.Status))
	}
	_ = h.Bot.SendMessage(ctx, m.Chat.ID, b.String(), nil)
}

func (h *Handler) handleAdminBlockShop(ctx context.Context, m *Message, blocked bool) {
	if !h.adminOnly(m) { return }
	parts := strings.Fields(m.Text)
	if len(parts) != 2 { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Format: /blockshop <id> yoki /unblockshop <id>", nil); return }
	id, _ := strconv.ParseInt(parts[1], 10, 64)
	if err := h.Repo.SetShopBlocked(ctx, id, blocked); err != nil { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Xatolik: "+err.Error(), nil); return }
	if blocked { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "✅ Do'kon bloklandi", nil) } else { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "✅ Do'kon blokdan chiqarildi", nil) }
}
func (h *Handler) handleAdminFeatureShop(ctx context.Context, m *Message, featured bool) {
	if !h.adminOnly(m) { return }
	parts := strings.Fields(m.Text)
	if len(parts) != 2 { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Format: /featureshop <id>", nil); return }
	id, _ := strconv.ParseInt(parts[1], 10, 64)
	if err := h.Repo.SetShopFeatured(ctx, id, featured); err != nil { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Xatolik: "+err.Error(), nil); return }
	_ = h.Bot.SendMessage(ctx, m.Chat.ID, "✅ Tayyor", nil)
}
func (h *Handler) handleAdminDeleteShop(ctx context.Context, m *Message) {
	if !h.adminOnly(m) { return }
	parts := strings.Fields(m.Text)
	if len(parts) != 2 { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Format: /delshop <id>", nil); return }
	id, _ := strconv.ParseInt(parts[1], 10, 64)
	if err := h.Repo.DeleteShop(ctx, id); err != nil { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Xatolik: "+err.Error(), nil); return }
	_ = h.Bot.SendMessage(ctx, m.Chat.ID, "✅ Do'kon o'chirildi", nil)
}
func (h *Handler) handleAdminFeaturePhone(ctx context.Context, m *Message, featured bool) {
	if !h.adminOnly(m) { return }
	parts := strings.Fields(m.Text)
	if len(parts) != 2 { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Format: /featurephone <id>", nil); return }
	id, _ := strconv.ParseInt(parts[1], 10, 64)
	if err := h.Repo.SetPhoneFeatured(ctx, id, featured); err != nil { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Xatolik: "+err.Error(), nil); return }
	_ = h.Bot.SendMessage(ctx, m.Chat.ID, "✅ Tayyor", nil)
}
func (h *Handler) handleAdminDiscount(ctx context.Context, m *Message) {
	if !h.adminOnly(m) { return }
	parts := strings.Fields(m.Text)
	if len(parts) != 3 { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Format: /discount <phone_id> <foiz>", nil); return }
	id, _ := strconv.ParseInt(parts[1], 10, 64)
	percent, _ := strconv.Atoi(parts[2])
	if err := h.Repo.SetPhoneDiscount(ctx, id, percent); err != nil { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Xatolik: "+err.Error(), nil); return }
	_ = h.Bot.SendMessage(ctx, m.Chat.ID, "✅ Chegirma qo'yildi", nil)
}
func (h *Handler) handleAdminAddPromo(ctx context.Context, m *Message) {
	if !h.adminOnly(m) { return }
	// /promo <shop_id|0> <days> <text>
	parts := strings.SplitN(strings.TrimSpace(m.Text), " ", 4)
	if len(parts) < 4 { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Format: /promo <shop_id|0> <kun> <matn>", nil); return }
	shopID, _ := strconv.ParseInt(parts[1], 10, 64)
	days, _ := strconv.Atoi(parts[2])
	text := strings.TrimSpace(parts[3])
	var sid *int64
	if shopID > 0 { sid = &shopID }
	if err := h.Repo.AddPromotion(ctx, sid, text, "", 0, days); err != nil { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Xatolik: "+err.Error(), nil); return }
	_ = h.Bot.SendMessage(ctx, m.Chat.ID, "✅ Promo/ticker qo'shildi", nil)
}
func (h *Handler) handleAdminPromos(ctx context.Context, m *Message) {
	if !h.adminOnly(m) { return }
	items, err := h.Repo.ListPromotions(ctx)
	if err != nil { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Xatolik: "+err.Error(), nil); return }
	if len(items) == 0 { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Promo yo'q", nil); return }
	var b strings.Builder
	b.WriteString("🎉 <b>Promolar</b>\n\n")
	for _, it := range items {
		b.WriteString(fmt.Sprintf("#%v %v (%v)\n", it["id"], it["title"], it["shop_name"]))
	}
	_ = h.Bot.SendMessage(ctx, m.Chat.ID, b.String(), nil)
}
func (h *Handler) handleAdminDelPromo(ctx context.Context, m *Message) {
	if !h.adminOnly(m) { return }
	parts := strings.Fields(m.Text)
	if len(parts) != 2 { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Format: /delpromo <id>", nil); return }
	id, _ := strconv.ParseInt(parts[1], 10, 64)
	if err := h.Repo.DeletePromotion(ctx, id); err != nil { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Xatolik: "+err.Error(), nil); return }
	_ = h.Bot.SendMessage(ctx, m.Chat.ID, "✅ Promo o'chirildi", nil)
}
func (h *Handler) handleAdminBanner(ctx context.Context, m *Message) {
	if !h.adminOnly(m) { return }
	text := strings.TrimSpace(strings.TrimPrefix(m.Text, "/banner"))
	if text == "" { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Format: /banner <matn>", nil); return }
	if err := h.Repo.SetSetting(ctx, "banner_text", text); err != nil { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Xatolik: "+err.Error(), nil); return }
	_ = h.Bot.SendMessage(ctx, m.Chat.ID, "✅ Banner yangilandi", nil)
}

func (h *Handler) handleAdminMalls(ctx context.Context, m *Message) {
	if !h.adminOnly(m) { return }
	malls, err := h.Repo.ListMalls(ctx)
	if err != nil { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Xatolik: "+err.Error(), nil); return }
	var b strings.Builder
	b.WriteString("🏬 <b>Mallar</b>\n\n")
	for _, ml := range malls {
		b.WriteString(fmt.Sprintf("#%d %s (%s)\n", ml.ID, ml.Name, ml.Slug))
	}
	_ = h.Bot.SendMessage(ctx, m.Chat.ID, b.String(), nil)
}

func (h *Handler) handleAdminSetTicker(ctx context.Context, m *Message) {
	if !h.adminOnly(m) { return }
	v := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(m.Text, "/setticker")))
	if v != "on" && v != "off" { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Format: /setticker on|off", nil); return }
	val := "0"
	if v == "on" { val = "1" }
	if err := h.Repo.SetSetting(ctx, "ticker_enabled", val); err != nil { _ = h.Bot.SendMessage(ctx, m.Chat.ID, "Xatolik: "+err.Error(), nil); return }
	_ = h.Bot.SendMessage(ctx, m.Chat.ID, "✅ Ticker: "+v, nil)
}
