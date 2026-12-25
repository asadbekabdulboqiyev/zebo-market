package worker

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/zebo-market/zebo-market/internal/repository/postgres"
	"github.com/zebo-market/zebo-market/internal/transport/telegram"
)

type BillingWorker struct {
	Repo      *postgres.Repo
	Bot       *telegram.Client
	Logger    *slog.Logger
	FreeLimit int
	Interval  time.Duration
}

func NewBillingWorker(repo *postgres.Repo, bot *telegram.Client, logger *slog.Logger) *BillingWorker {
	return &BillingWorker{Repo: repo, Bot: bot, Logger: logger, FreeLimit: 3, Interval: time.Hour}
}

func (w *BillingWorker) Run(ctx context.Context) {
	ticker := time.NewTicker(w.Interval)
	defer ticker.Stop()
	w.Logger.Info("billing worker started", "interval", w.Interval.String())

	// run once on start
	w.tick(ctx)

	for {
		select {
		case <-ctx.Done():
			w.Logger.Info("billing worker stopped")
			return
		case <-ticker.C:
			w.tick(ctx)
		}
	}
}

func (w *BillingWorker) tick(ctx context.Context) {
	// 1) Expire subscriptions and hide excess listings
	hidden, err := w.Repo.ExpireSubscriptions(ctx, w.FreeLimit)
	if err != nil {
		w.Logger.Error("expire subscriptions failed", "err", err)
	} else if hidden > 0 {
		w.Logger.Info("expired subscriptions processed", "hidden_listings", hidden)
	}

	// 2) Remind shops expiring in 3 days
	w.remind(ctx, 72*time.Hour, "3 kun")
	// 3) Remind shops expiring in 1 day (window 23-25h to avoid duplicates; simple approach)
	w.remind(ctx, 24*time.Hour, "1 kun")
}

func (w *BillingWorker) remind(ctx context.Context, within time.Duration, label string) {
	shops, err := w.Repo.ShopsExpiringIn(ctx, within)
	if err != nil {
		w.Logger.Error("list expiring shops failed", "err", err, "within", within.String())
		return
	}
	now := time.Now()
	for _, s := range shops {
		if s.SubscriptionExpiresAt == nil {
			continue
		}
		remaining := s.SubscriptionExpiresAt.Sub(now)
		// Only remind in the last window for the given label to reduce spam.
		// 3-day reminder: between 48h and 72h. 1-day: between 0 and 25h.
		if label == "3 kun" && (remaining < 48*time.Hour || remaining > 72*time.Hour) {
			continue
		}
		if label == "1 kun" && remaining > 25*time.Hour {
			continue
		}

		var ownerTgID int64
		err := w.Repo.Pool.QueryRow(ctx, `SELECT u.telegram_id FROM users u WHERE u.id=$1`, s.OwnerUserID).Scan(&ownerTgID)
		if err != nil || ownerTgID == 0 {
			continue
		}

		msg := fmt.Sprintf("⏰ <b>Obuna eslatmasi</b>\n\nDo'kon: <b>%s</b>\nObuna muddati tugashiga <b>%s</b> qoldi.\n\nTo'lovni vaqtida qiling, aks holda FREE limit (3 ta e'lon) qo'llanadi va ortiqcha e'lonlar yashiriladi.\n\nTo'lov uchun: /start → to'lov bo'limi (Payme/Click).", s.ShopName, label)
		if err := w.Bot.SendMessage(ctx, ownerTgID, msg, nil); err != nil {
			w.Logger.Error("send reminder failed", "err", err, "shop_id", s.ID)
		}
	}
}
