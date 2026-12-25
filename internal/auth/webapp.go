package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

var (
	ErrMissingHash     = errors.New("webapp auth: missing hash")
	ErrInvalidHash     = errors.New("webapp auth: invalid hash")
	ErrMissingAuthDate = errors.New("webapp auth: missing auth_date")
	ErrExpired         = errors.New("webapp auth: initData expired")
	ErrMalformed       = errors.New("webapp auth: malformed initData")
)

// TelegramUser represents the user object inside initData.
type TelegramUser struct {
	ID           int64  `json:"id"`
	FirstName    string `json:"first_name"`
	LastName     string `json:"last_name"`
	Username     string `json:"username"`
	LanguageCode string `json:"language_code"`
	IsPremium    bool   `json:"is_premium"`
	PhotoURL     string `json:"photo_url"`
}

// InitData is the validated payload from Telegram Mini App.
type InitData struct {
	QueryID      string       `json:"query_id"`
	User         TelegramUser `json:"user"`
	AuthDate     time.Time    `json:"auth_date"`
	StartParam   string       `json:"start_param"`
	ChatType     string       `json:"chat_type"`
	ChatInstance string       `json:"chat_instance"`
	Hash         string       `json:"hash"`
	Raw          string       `json:"-"`
}

// ValidateInitData validates Telegram WebApp initData per official algorithm.
// https://core.telegram.org/bots/webapps#validating-data-received-via-the-mini-app
func ValidateInitData(initData string, botToken string, maxAge time.Duration) (*InitData, error) {
	if strings.TrimSpace(initData) == "" {
		return nil, ErrMalformed
	}
	values, err := url.ParseQuery(initData)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrMalformed, err)
	}

	hash := values.Get("hash")
	if hash == "" {
		return nil, ErrMissingHash
	}

	authDateStr := values.Get("auth_date")
	if authDateStr == "" {
		return nil, ErrMissingAuthDate
	}
	authUnix, err := strconv.ParseInt(authDateStr, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid auth_date", ErrMalformed)
	}
	authDate := time.Unix(authUnix, 0).UTC()
	if maxAge > 0 {
		if time.Since(authDate) > maxAge {
			return nil, ErrExpired
		}
		// also reject far-future timestamps (clock skew tolerance 5 min)
		if authDate.After(time.Now().Add(5 * time.Minute)) {
			return nil, ErrExpired
		}
	}

	// Build data_check_string: sorted key=value pairs excluding hash, joined by \n
	pairs := make([]string, 0, len(values))
	for k, vs := range values {
		if k == "hash" {
			continue
		}
		// Telegram uses the single value; preserve as-is.
		for _, v := range vs {
			pairs = append(pairs, k+"="+v)
		}
	}
	sort.Strings(pairs)
	dataCheckString := strings.Join(pairs, "\n")

	// secret_key = HMAC_SHA256("WebAppData", bot_token)
	secretMAC := hmac.New(sha256.New, []byte("WebAppData"))
	secretMAC.Write([]byte(botToken))
	secretKey := secretMAC.Sum(nil)

	// expected hash = HMAC_SHA256(secret_key, data_check_string)
	dataMAC := hmac.New(sha256.New, secretKey)
	dataMAC.Write([]byte(dataCheckString))
	expectedHash := hex.EncodeToString(dataMAC.Sum(nil))

	if !hmac.Equal([]byte(strings.ToLower(hash)), []byte(strings.ToLower(expectedHash))) {
		return nil, ErrInvalidHash
	}

	out := &InitData{
		QueryID:      values.Get("query_id"),
		AuthDate:     authDate,
		StartParam:   values.Get("start_param"),
		ChatType:     values.Get("chat_type"),
		ChatInstance: values.Get("chat_instance"),
		Hash:         hash,
		Raw:          initData,
	}

	if userStr := values.Get("user"); userStr != "" {
		if err := json.Unmarshal([]byte(userStr), &out.User); err != nil {
			return nil, fmt.Errorf("%w: invalid user json: %v", ErrMalformed, err)
		}
	}
	if out.User.ID == 0 {
		return nil, fmt.Errorf("%w: missing user.id", ErrMalformed)
	}

	return out, nil
}

// SignInitData creates a valid initData string for tests/dev tools.
func SignInitData(values map[string]string, botToken string) string {
	pairs := make([]string, 0, len(values))
	copied := url.Values{}
	for k, v := range values {
		copied.Set(k, v)
		pairs = append(pairs, k+"="+v)
	}
	sort.Strings(pairs)
	dataCheckString := strings.Join(pairs, "\n")

	secretMAC := hmac.New(sha256.New, []byte("WebAppData"))
	secretMAC.Write([]byte(botToken))
	secretKey := secretMAC.Sum(nil)

	dataMAC := hmac.New(sha256.New, secretKey)
	dataMAC.Write([]byte(dataCheckString))
	hash := hex.EncodeToString(dataMAC.Sum(nil))
	copied.Set("hash", hash)
	return copied.Encode()
}
