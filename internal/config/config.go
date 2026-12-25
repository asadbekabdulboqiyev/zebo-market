package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	AppEnv      string
	HTTPAddr    string
	BaseURL     string // public base URL (for webhooks)
	BotToken    string
	BotUsername string
	WebAppURL   string // Telegram Mini App URL

	DatabaseURL string
	RedisURL    string

	PaymeMerchantID     string
	PaymeKey            string // secret key
	PaymeTestKey        string
	ClickServiceID      string
	ClickMerchantID     string
	ClickSecretKey      string
	ClickMerchantUserID string

	DefaultUSDToUZS  float64
	AdminTelegramIDs []int64

	InitDataMaxAge time.Duration
}

func Load() *Config {
	cfg := &Config{
		AppEnv:      getEnv("APP_ENV", "development"),
		HTTPAddr:    func() string { if v:=os.Getenv("HTTP_ADDR"); v!="" { return v }; if p:=os.Getenv("PORT"); p!="" { return ":"+p }; return ":8080" }(),
		BaseURL:     getEnv("BASE_URL", "http://localhost:8080"),
		BotToken:    getEnv("BOT_TOKEN", ""),
		BotUsername: getEnv("BOT_USERNAME", "zebo_market_bot"),
		WebAppURL:   getEnv("WEBAPP_URL", "http://localhost:3000"),

		DatabaseURL: getEnv("DATABASE_URL", "postgres://zebo:zebo@localhost:5432/zebo?sslmode=disable"),
		RedisURL:    getEnv("REDIS_URL", "redis://localhost:6379/0"),

		PaymeMerchantID:     getEnv("PAYME_MERCHANT_ID", ""),
		PaymeKey:            getEnv("PAYME_KEY", ""),
		PaymeTestKey:        getEnv("PAYME_TEST_KEY", ""),
		ClickServiceID:      getEnv("CLICK_SERVICE_ID", ""),
		ClickMerchantID:     getEnv("CLICK_MERCHANT_ID", ""),
		ClickSecretKey:      getEnv("CLICK_SECRET_KEY", ""),
		ClickMerchantUserID: getEnv("CLICK_MERCHANT_USER_ID", ""),

		DefaultUSDToUZS: getEnvFloat("USD_UZS_RATE", 12600),
		InitDataMaxAge:  time.Duration(getEnvInt("INIT_DATA_MAX_AGE_SECONDS", 86400)) * time.Second,
	}
	cfg.AdminTelegramIDs = parseInt64List(getEnv("ADMIN_TELEGRAM_IDS", ""))
	return cfg
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getEnvInt(key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}

func getEnvFloat(key string, def float64) float64 {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	n, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return def
	}
	return n
}

func parseInt64List(s string) []int64 {
	if s == "" {
		return nil
	}
	var out []int64
	cur := ""
	for i := 0; i <= len(s); i++ {
		if i == len(s) || s[i] == ',' || s[i] == ' ' {
			if cur != "" {
				n, err := strconv.ParseInt(cur, 10, 64)
				if err == nil {
					out = append(out, n)
				}
				cur = ""
			}
			continue
		}
		cur += string(s[i])
	}
	return out
}
