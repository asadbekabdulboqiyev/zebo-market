package payment

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/zebo-market/zebo-market/internal/domain"
	"github.com/zebo-market/zebo-market/internal/repository/postgres"
)

// Click implements Click Merchant API (prepare/complete).
// https://docs.click.uz/
type Click struct {
	Repo           *postgres.Repo
	ServiceID      string
	MerchantID     string
	SecretKey      string
	MerchantUserID string
}

type clickPrepareRequest struct {
	ClickTransID    int64   `json:"click_trans_id"`
	ServiceID       int64   `json:"service_id"`
	ClickPaydocID   int64   `json:"click_paydoc_id"`
	MerchantTransID string  `json:"merchant_trans_id"` // our payment id
	Amount          float64 `json:"amount"`
	Action          int     `json:"action"` // 0 prepare
	Error           int     `json:"error"`
	ErrorNote       string  `json:"error_note"`
	SignTime        string  `json:"sign_time"`
	SignString      string  `json:"sign_string"`
}

type clickCompleteRequest struct {
	ClickTransID      int64   `json:"click_trans_id"`
	ServiceID         int64   `json:"service_id"`
	ClickPaydocID     int64   `json:"click_paydoc_id"`
	MerchantTransID   string  `json:"merchant_trans_id"`
	MerchantPrepareID int64   `json:"merchant_prepare_id"`
	Amount            float64 `json:"amount"`
	Action            int     `json:"action"` // 1 complete
	Error             int     `json:"error"`
	ErrorNote         string  `json:"error_note"`
	SignTime          string  `json:"sign_time"`
	SignString        string  `json:"sign_string"`
}

func (c *Click) HandlePrepare(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeClickJSON(w, 400, map[string]any{"error": -8, "error_note": "Invalid request"})
		return
	}
	req := clickPrepareRequest{
		ClickTransID:    parseInt64(r.FormValue("click_trans_id")),
		ServiceID:       parseInt64(r.FormValue("service_id")),
		ClickPaydocID:   parseInt64(r.FormValue("click_paydoc_id")),
		MerchantTransID: r.FormValue("merchant_trans_id"),
		Amount:          parseFloat(r.FormValue("amount")),
		Action:          parseInt(r.FormValue("action")),
		Error:           parseInt(r.FormValue("error")),
		ErrorNote:       r.FormValue("error_note"),
		SignTime:        r.FormValue("sign_time"),
		SignString:      r.FormValue("sign_string"),
	}

	// Verify signature: md5(click_trans_id + service_id + SECRET_KEY + merchant_trans_id + amount + action + sign_time)
	sign := md5Hex(fmt.Sprintf("%d%d%s%s%s%d%s",
		req.ClickTransID, req.ServiceID, c.SecretKey, req.MerchantTransID, fmtAmount(req.Amount), req.Action, req.SignTime))
	if sign != req.SignString {
		writeClickJSON(w, 200, map[string]any{"error": -1, "error_note": "SIGN CHECK FAILED"})
		return
	}
	if strconv.FormatInt(req.ServiceID, 10) != c.ServiceID {
		writeClickJSON(w, 200, map[string]any{"error": -5, "error_note": "Service not found"})
		return
	}

	paymentID, err := strconv.ParseInt(req.MerchantTransID, 10, 64)
	if err != nil {
		writeClickJSON(w, 200, map[string]any{"error": -5, "error_note": "Invalid merchant_trans_id"})
		return
	}
	pay, err := c.Repo.GetPaymentByID(r.Context(), paymentID)
	if err != nil || pay == nil || pay.Provider != domain.ProviderClick {
		writeClickJSON(w, 200, map[string]any{"error": -5, "error_note": "Order not found"})
		return
	}
	// Amount check (Click sends UZS as float like 10000.00)
	if int64(req.Amount*100) != pay.AmountTiyin && int64(req.Amount) != pay.AmountTiyin/100 {
		// allow UZS comparison
		if int64(req.Amount) != pay.AmountTiyin/100 {
			writeClickJSON(w, 200, map[string]any{"error": -2, "error_note": "Incorrect amount"})
			return
		}
	}
	if pay.Status == domain.PaymentCompleted {
		writeClickJSON(w, 200, map[string]any{"error": -4, "error_note": "Already paid"})
		return
	}
	if pay.Status == domain.PaymentCancelled {
		writeClickJSON(w, 200, map[string]any{"error": -9, "error_note": "Cancelled"})
		return
	}

	// Bind provider tx
	providerTxID := strconv.FormatInt(req.ClickTransID, 10)
	if err := c.Repo.SetPaymentProviderTxID(r.Context(), pay.ID, providerTxID); err != nil {
		writeClickJSON(w, 200, map[string]any{"error": -7, "error_note": "Failed to update order"})
		return
	}
	_, _ = c.Repo.Pool.Exec(r.Context(), `UPDATE payments SET status='PROCESSING', updated_at=NOW() WHERE id=$1 AND status IN ('PENDING','PROCESSING')`, pay.ID)

	writeClickJSON(w, 200, map[string]any{
		"click_trans_id":      req.ClickTransID,
		"merchant_trans_id":   req.MerchantTransID,
		"merchant_prepare_id": pay.ID,
		"error":               0,
		"error_note":          "Success",
	})
}

func (c *Click) HandleComplete(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeClickJSON(w, 400, map[string]any{"error": -8, "error_note": "Invalid request"})
		return
	}
	req := clickCompleteRequest{
		ClickTransID:      parseInt64(r.FormValue("click_trans_id")),
		ServiceID:         parseInt64(r.FormValue("service_id")),
		ClickPaydocID:     parseInt64(r.FormValue("click_paydoc_id")),
		MerchantTransID:   r.FormValue("merchant_trans_id"),
		MerchantPrepareID: parseInt64(r.FormValue("merchant_prepare_id")),
		Amount:            parseFloat(r.FormValue("amount")),
		Action:            parseInt(r.FormValue("action")),
		Error:             parseInt(r.FormValue("error")),
		ErrorNote:         r.FormValue("error_note"),
		SignTime:          r.FormValue("sign_time"),
		SignString:        r.FormValue("sign_string"),
	}

	// sign: md5(click_trans_id + service_id + SECRET_KEY + merchant_trans_id + merchant_prepare_id + amount + action + sign_time)
	sign := md5Hex(fmt.Sprintf("%d%d%s%s%d%s%d%s",
		req.ClickTransID, req.ServiceID, c.SecretKey, req.MerchantTransID, req.MerchantPrepareID, fmtAmount(req.Amount), req.Action, req.SignTime))
	if sign != req.SignString {
		writeClickJSON(w, 200, map[string]any{"error": -1, "error_note": "SIGN CHECK FAILED"})
		return
	}

	paymentID, err := strconv.ParseInt(req.MerchantTransID, 10, 64)
	if err != nil {
		writeClickJSON(w, 200, map[string]any{"error": -5, "error_note": "Order not found"})
		return
	}
	pay, err := c.Repo.GetPaymentByID(r.Context(), paymentID)
	if err != nil || pay == nil || pay.Provider != domain.ProviderClick {
		writeClickJSON(w, 200, map[string]any{"error": -5, "error_note": "Order not found"})
		return
	}
	if req.Error < 0 {
		_ = c.Repo.CancelPayment(r.Context(), domain.ProviderClick, strconv.FormatInt(req.ClickTransID, 10), "click_error:"+strconv.Itoa(req.Error))
		writeClickJSON(w, 200, map[string]any{
			"click_trans_id":      req.ClickTransID,
			"merchant_trans_id":   req.MerchantTransID,
			"merchant_confirm_id": pay.ID,
			"error":               -9,
			"error_note":          "Cancelled",
		})
		return
	}

	providerTxID := strconv.FormatInt(req.ClickTransID, 10)
	// ensure provider tx id is set
	if pay.ProviderTxID == "" {
		_ = c.Repo.SetPaymentProviderTxID(r.Context(), pay.ID, providerTxID)
	}
	completed, err := c.Repo.CompletePayment(r.Context(), domain.ProviderClick, providerTxID)
	if err != nil {
		// if already completed, treat as success (idempotency)
		if pay.Status == domain.PaymentCompleted {
			writeClickJSON(w, 200, map[string]any{"click_trans_id": req.ClickTransID, "merchant_trans_id": req.MerchantTransID, "merchant_confirm_id": pay.ID, "error": 0, "error_note": "Success"})
			return
		}
		writeClickJSON(w, 200, map[string]any{"error": -7, "error_note": "Failed"})
		return
	}
	_ = completed
	writeClickJSON(w, 200, map[string]any{
		"click_trans_id":      req.ClickTransID,
		"merchant_trans_id":   req.MerchantTransID,
		"merchant_confirm_id": pay.ID,
		"error":               0,
		"error_note":          "Success",
	})
}

func md5Hex(s string) string {
	sum := md5.Sum([]byte(s))
	return hex.EncodeToString(sum[:])
}

func parseInt64(s string) int64   { v, _ := strconv.ParseInt(s, 10, 64); return v }
func parseInt(s string) int       { v, _ := strconv.Atoi(s); return v }
func parseFloat(s string) float64 { v, _ := strconv.ParseFloat(s, 64); return v }
func fmtAmount(v float64) string {
	// Click expects amount like "10000.00" or "10000"
	if v == float64(int64(v)) {
		return strconv.FormatInt(int64(v), 10)
	}
	return strconv.FormatFloat(v, 'f', 2, 64)
}

func writeClickJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
