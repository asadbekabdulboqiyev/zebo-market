package telegram

import (
	"mime/multipart"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Client struct {
	Token string
	API   string
	HTTP  *http.Client
}

func NewClient(token string) *Client {
	return &Client{
		Token: token,
		API:   "https://api.telegram.org",
		HTTP:  &http.Client{Timeout: 30 * time.Second},
	}
}

type APIResponse struct {
	Ok          bool            `json:"ok"`
	Result      json.RawMessage `json:"result"`
	Description string          `json:"description"`
}

func (c *Client) do(ctx context.Context, method string, payload any, out any) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("%s/bot%s/%s", c.API, c.Token, method), bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var ar APIResponse
	if err := json.Unmarshal(body, &ar); err != nil {
		return fmt.Errorf("telegram decode: %w: %s", err, string(body))
	}
	if !ar.Ok {
		return fmt.Errorf("telegram %s: %s", method, ar.Description)
	}
	if out != nil && len(ar.Result) > 0 {
		return json.Unmarshal(ar.Result, out)
	}
	return nil
}

type Update struct {
	UpdateID          int64          `json:"update_id"`
	Message           *Message       `json:"message"`
	EditedMessage     *Message       `json:"edited_message"`
	ChannelPost       *Message       `json:"channel_post"`
	EditedChannelPost *Message       `json:"edited_channel_post"`
	CallbackQuery     *CallbackQuery `json:"callback_query"`
}

type Message struct {
	MessageID int64       `json:"message_id"`
	From      *User       `json:"from"`
	Chat      Chat        `json:"chat"`
	Date      int64       `json:"date"`
	Text      string      `json:"text"`
	Caption   string      `json:"caption"`
	Photo     []PhotoSize `json:"photo"`
}

type PhotoSize struct {
	FileID string `json:"file_id"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

type User struct {
	ID           int64  `json:"id"`
	IsBot        bool   `json:"is_bot"`
	FirstName    string `json:"first_name"`
	LastName     string `json:"last_name"`
	Username     string `json:"username"`
	LanguageCode string `json:"language_code"`
}

type Chat struct {
	ID       int64  `json:"id"`
	Type     string `json:"type"`
	Title    string `json:"title"`
	Username string `json:"username"`
}

type CallbackQuery struct {
	ID      string   `json:"id"`
	From    User     `json:"from"`
	Message *Message `json:"message"`
	Data    string   `json:"data"`
}

type InlineKeyboardMarkup struct {
	InlineKeyboard [][]InlineKeyboardButton `json:"inline_keyboard"`
}
type InlineKeyboardButton struct {
	Text         string      `json:"text"`
	CallbackData string      `json:"callback_data,omitempty"`
	URL          string      `json:"url,omitempty"`
	WebApp       *WebAppInfo `json:"web_app,omitempty"`
}
type WebAppInfo struct {
	URL string `json:"url"`
}

type ReplyKeyboardMarkup struct {
	Keyboard       [][]KeyboardButton `json:"keyboard"`
	ResizeKeyboard bool               `json:"resize_keyboard"`
}
type KeyboardButton struct {
	Text   string      `json:"text"`
	WebApp *WebAppInfo `json:"web_app,omitempty"`
}

func (c *Client) SendMessage(ctx context.Context, chatID int64, text string, markup any) error {
	payload := map[string]any{
		"chat_id":                  chatID,
		"text":                     text,
		"parse_mode":               "HTML",
		"disable_web_page_preview": true,
	}
	if markup != nil {
		payload["reply_markup"] = markup
	}
	return c.do(ctx, "sendMessage", payload, nil)
}

func (c *Client) AnswerCallback(ctx context.Context, id string, text string) error {
	return c.do(ctx, "answerCallbackQuery", map[string]any{"callback_query_id": id, "text": text}, nil)
}

func (c *Client) EditMessageText(ctx context.Context, chatID int64, messageID int64, text string, markup any) error {
	payload := map[string]any{"chat_id": chatID, "message_id": messageID, "text": text, "parse_mode": "HTML", "disable_web_page_preview": true}
	if markup != nil {
		payload["reply_markup"] = markup
	}
	return c.do(ctx, "editMessageText", payload, nil)
}

func (c *Client) SetWebhook(ctx context.Context, url string, secret string) error {
	payload := map[string]any{"url": url, "secret_token": secret, "allowed_updates": []string{"message", "edited_message", "channel_post", "edited_channel_post", "callback_query"}}
	return c.do(ctx, "setWebhook", payload, nil)
}

func (c *Client) GetUpdates(ctx context.Context, offset int64, timeout int) ([]Update, error) {
	var res []Update
	err := c.do(ctx, "getUpdates", map[string]any{"offset": offset, "timeout": timeout, "allowed_updates": []string{"message", "edited_message", "channel_post", "edited_channel_post", "callback_query"}}, &res)
	return res, err
}

func (c *Client) SendPhotoFileID(ctx context.Context, chatID int64, filename string, data []byte) (string, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	_ = w.WriteField("chat_id", fmt.Sprintf("%d", chatID))
	fw, err := w.CreateFormFile("photo", filename)
	if err != nil { return "", err }
	if _, err := fw.Write(data); err != nil { return "", err }
	_ = w.Close()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("%s/bot%s/sendPhoto", c.API, c.Token), &buf)
	if err != nil { return "", err }
	req.Header.Set("Content-Type", w.FormDataContentType())
	resp, err := c.HTTP.Do(req)
	if err != nil { return "", err }
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var ar APIResponse
	if err := json.Unmarshal(body, &ar); err != nil { return "", fmt.Errorf("telegram decode: %w: %s", err, string(body)) }
	if !ar.Ok { return "", fmt.Errorf("telegram sendPhoto: %s", ar.Description) }
	var msg struct { Photo []PhotoSize `json:"photo"` }
	if err := json.Unmarshal(ar.Result, &msg); err != nil { return "", err }
	if len(msg.Photo) == 0 { return "", fmt.Errorf("no photo returned") }
	return msg.Photo[len(msg.Photo)-1].FileID, nil
}
