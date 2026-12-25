package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/zebo-market/zebo-market/internal/config"
	"github.com/zebo-market/zebo-market/internal/parser"
	"github.com/zebo-market/zebo-market/internal/repository/postgres"
	tgbot "github.com/zebo-market/zebo-market/internal/transport/telegram"
)

func main() {
	_ = godotenv.Load()
	cfg := config.Load()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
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

	repo := postgres.New(pool)
	botClient := tgbot.NewClient(cfg.BotToken)
	h := tgbot.NewHandler(botClient, repo, parser.New(), logger, cfg.WebAppURL, cfg.AdminTelegramIDs, cfg.DefaultUSDToUZS)

	logger.Info("bot polling started")
	var offset int64
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}
		updates, err := botClient.GetUpdates(ctx, offset, 25)
		if err != nil {
			logger.Error("getUpdates failed", "err", err)
			time.Sleep(2 * time.Second)
			continue
		}
		for _, u := range updates {
			offset = u.UpdateID + 1
			upd := u
			go h.HandleUpdate(context.Background(), upd)
		}
	}
}
