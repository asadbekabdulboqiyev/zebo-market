package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
	"github.com/zebo-market/zebo-market/internal/config"
	"github.com/zebo-market/zebo-market/internal/parser"
	"github.com/zebo-market/zebo-market/internal/payment"
	"github.com/zebo-market/zebo-market/internal/repository/postgres"
	httptransport "github.com/zebo-market/zebo-market/internal/transport/httptransport"
	tgbot "github.com/zebo-market/zebo-market/internal/transport/telegram"
	"github.com/zebo-market/zebo-market/internal/worker"
)

func main() {
	_ = godotenv.Load()
	cfg := config.Load()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("db connect failed", "err", err)
		os.Exit(1)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		logger.Error("db ping failed", "err", err)
		os.Exit(1)
	}
	logger.Info("database connected")
	// lightweight idempotent migration for orders (real-store flow)
	_, _ = pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS orders (
  id BIGSERIAL PRIMARY KEY,
  phone_id BIGINT NOT NULL REFERENCES phones(id) ON DELETE CASCADE,
  shop_id BIGINT NOT NULL REFERENCES shops(id) ON DELETE CASCADE,
  buyer_user_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
  buyer_name TEXT,
  buyer_phone TEXT,
  buyer_tg_id BIGINT,
  note TEXT,
  status TEXT NOT NULL DEFAULT 'NEW',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_orders_shop ON orders(shop_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_orders_phone ON orders(phone_id);
ALTER TABLE orders ADD COLUMN IF NOT EXISTS delivery_type TEXT DEFAULT 'pickup';
ALTER TABLE orders ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();
CREATE TABLE IF NOT EXISTS audit_logs (
  id BIGSERIAL PRIMARY KEY,
  actor_tg_id BIGINT,
  action TEXT NOT NULL,
  entity TEXT,
  entity_id BIGINT,
  meta JSONB DEFAULT '{}'::jsonb,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE TABLE IF NOT EXISTS reports (
  id BIGSERIAL PRIMARY KEY,
  phone_id BIGINT REFERENCES phones(id) ON DELETE CASCADE,
  shop_id BIGINT REFERENCES shops(id) ON DELETE CASCADE,
  reporter_tg_id BIGINT,
  reason TEXT NOT NULL,
  details TEXT,
  status TEXT NOT NULL DEFAULT 'NEW',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_reports_status ON reports(status, created_at DESC);
CREATE TABLE IF NOT EXISTS images (
  id BIGSERIAL PRIMARY KEY,
  owner_tg_id BIGINT,
  filename TEXT,
  content_type TEXT,
  data BYTEA NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_images_owner ON images(owner_tg_id, created_at DESC);`)

	// Redis (optional but configured)
	rdb := redis.NewClient(&redis.Options{Addr: redisAddr(cfg.RedisURL)})
	if err := rdb.Ping(ctx).Err(); err != nil {
		logger.Warn("redis not available, continuing without cache/rate-limit", "err", err)
	} else {
		logger.Info("redis connected")
		defer rdb.Close()
	}

	repo := postgres.New(pool)
	botClient := tgbot.NewClient(cfg.BotToken)
	phoneParser := parser.New()

	payme := &payment.Payme{Repo: repo, MerchantID: cfg.PaymeMerchantID, Key: cfg.PaymeKey, TestKey: cfg.PaymeTestKey, AllowTest: cfg.AppEnv != "production"}
	click := &payment.Click{Repo: repo, ServiceID: cfg.ClickServiceID, MerchantID: cfg.ClickMerchantID, SecretKey: cfg.ClickSecretKey, MerchantUserID: cfg.ClickMerchantUserID}

	srv := httptransport.NewServer(repo, cfg.BotToken, cfg.InitDataMaxAge, payme, click, cfg.AdminTelegramIDs, logger)
	router := srv.Router()

	// Telegram webhook endpoint
	botHandler := tgbot.NewHandler(botClient, repo, phoneParser, logger, cfg.WebAppURL, cfg.AdminTelegramIDs, cfg.DefaultUSDToUZS)
	mux := http.NewServeMux()
	mux.Handle("/", router)
	mux.HandleFunc("/telegram/webhook", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		var upd tgbot.Update
		if err := json.NewDecoder(r.Body).Decode(&upd); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		// process async to respond fast to Telegram
		go botHandler.HandleUpdate(context.Background(), upd)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	httpServer := &http.Server{Addr: cfg.HTTPAddr, Handler: mux, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}

	// Billing worker
	bw := worker.NewBillingWorker(repo, botClient, logger)
	go bw.Run(ctx)

	// Optional: set webhook if BASE_URL is public
	if cfg.BaseURL != "" && cfg.BotToken != "" && os.Getenv("SET_WEBHOOK") == "true" {
		webhookURL := cfg.BaseURL + "/telegram/webhook"
		if err := botClient.SetWebhook(ctx, webhookURL, os.Getenv("WEBHOOK_SECRET")); err != nil {
			logger.Error("set webhook failed", "err", err)
		} else {
			logger.Info("webhook set", "url", webhookURL)
		}
	}

	// Optional: polling mode for local dev
	if os.Getenv("BOT_POLLING") == "true" && cfg.BotToken != "" {
		go runPolling(ctx, botClient, botHandler, logger)
	}

	go func() {
		logger.Info("http server starting", "addr", cfg.HTTPAddr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("http server error", "err", err)
			stop()
		}
	}()

	<-ctx.Done()
	logger.Info("shutting down...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(shutdownCtx)
}

func runPolling(ctx context.Context, client *tgbot.Client, handler *tgbot.Handler, logger *slog.Logger) {
	logger.Info("bot polling started")
	var offset int64
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}
		updates, err := client.GetUpdates(ctx, offset, 25)
		if err != nil {
			logger.Error("getUpdates failed", "err", err)
			time.Sleep(2 * time.Second)
			continue
		}
		for _, u := range updates {
			offset = u.UpdateID + 1
			upd := u
			go handler.HandleUpdate(context.Background(), upd)
		}
	}
}

func redisAddr(redisURL string) string {
	// supports redis://host:port/db
	s := redisURL
	if len(s) > 8 && s[:8] == "redis://" {
		s = s[8:]
	}
	// strip db suffix
	for i := 0; i < len(s); i++ {
		if s[i] == '/' {
			s = s[:i]
			break
		}
	}
	if s == "" {
		return "localhost:6379"
	}
	return s
}
