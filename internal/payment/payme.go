package payment

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/zebo-market/zebo-market/internal/domain"
	"github.com/zebo-market/zebo-market/internal/repository/postgres"
)

// Payme implements Payme Merchant API JSON-RPC over HTTP.
// Docs: https://developers.paycom.uz/
type Payme struct {
	Repo       *postgres.Repo
	MerchantID string
	Key        string // live key; in test mode use test key
	TestKey    string
	AllowTest  bool
}

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type rpcResponse struct {
	JSONRPC string    `json:"jsonrpc"`
	ID      any       `json:"id"`
	Result  any       `json:"result,omitempty"`
	Error   *rpcError `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message any    `json:"message"`
	Data    string `json:"data,omitempty"`
}

func (e *rpcError) withData(d string) *rpcError { e.Data = d; return e }

var (
	errPaymeInvalidAmount    = &rpcError{Code: -31001, Message: "Invalid amount"}
	errPaymeOrderNotFound    = &rpcError{Code: -31050, Message: "Order not found"}
	errPaymeCantPerform      = &rpcError{Code: -31008, Message: "Cannot perform transaction"}
	errPaymeTxNotFound       = &rpcError{Code: -31003, Message: "Transaction not found"}
	errPaymeAlreadyPerformed = &rpcError{Code: -31006, Message: "Already performed"}
	errPaymeCanceled         = &rpcError{Code: -31007, Message: "Transaction cancelled"}
)

func (p *Payme) Handle(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if !p.authorize(r) {
		writeRPC(w, 0, nil, &rpcError{Code: -32504, Message: "Insufficient privilege"})
		return
	}

	var req rpcRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeRPC(w, 0, nil, &rpcError{Code: -32700, Message: "Parse error"})
		return
	}

	ctx := r.Context()
	switch req.Method {
	case "CheckPerformTransaction":
		p.checkPerform(ctx, w, req)
	case "CreateTransaction":
		p.createTransaction(ctx, w, req)
	case "PerformTransaction":
		p.performTransaction(ctx, w, req)
	case "CancelTransaction":
		p.cancelTransaction(ctx, w, req)
	case "CheckTransaction":
		p.checkTransaction(ctx, w, req)
	default:
		writeRPC(w, req.ID, nil, &rpcError{Code: -32601, Message: "Method not found"})
	}
}

func (p *Payme) authorize(r *http.Request) bool {
	auth := r.Header.Get("Authorization")
	if !strings.HasPrefix(auth, "Basic ") {
		return false
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(auth, "Basic "))
	if err != nil {
		return false
	}
	parts := strings.SplitN(string(raw), ":", 2)
	if len(parts) != 2 {
		return false
	}
	login, pass := parts[0], parts[1]
	if login != "Paycom" {
		return false
	}
	if pass == p.Key && p.Key != "" {
		return true
	}
	if p.AllowTest && pass == p.TestKey && p.TestKey != "" {
		return true
	}
	return false
}

type checkPerformParams struct {
	Amount  int64          `json:"amount"` // tiyin
	Account map[string]any `json:"account"`
}

func (p *Payme) checkPerform(ctx context.Context, w http.ResponseWriter, req rpcRequest) {
	var params checkPerformParams
	if err := json.Unmarshal(req.Params, &params); err != nil {
		writeRPC(w, req.ID, nil, &rpcError{Code: -32602, Message: "Invalid params"})
		return
	}
	paymentID, err := accountPaymentID(params.Account)
	if err != nil {
		writeRPC(w, req.ID, nil, errPaymeOrderNotFound.withData("payment_id"))
		return
	}
	pay, err := p.Repo.GetPaymentByID(ctx, paymentID)
	if err != nil || pay == nil || pay.Provider != domain.ProviderPayme {
		writeRPC(w, req.ID, nil, errPaymeOrderNotFound.withData("payment_id"))
		return
	}
	if pay.AmountTiyin != params.Amount {
		writeRPC(w, req.ID, nil, errPaymeInvalidAmount)
		return
	}
	if pay.Status != domain.PaymentPending {
		writeRPC(w, req.ID, nil, errPaymeCantPerform)
		return
	}
	writeRPC(w, req.ID, map[string]any{"allow": true}, nil)
}

type createTxParams struct {
	ID      string         `json:"id"` // payme transaction id
	Time    int64          `json:"time"`
	Amount  int64          `json:"amount"`
	Account map[string]any `json:"account"`
}

func (p *Payme) createTransaction(ctx context.Context, w http.ResponseWriter, req rpcRequest) {
	var params createTxParams
	if err := json.Unmarshal(req.Params, &params); err != nil {
		writeRPC(w, req.ID, nil, &rpcError{Code: -32602, Message: "Invalid params"})
		return
	}
	paymentID, err := accountPaymentID(params.Account)
	if err != nil {
		writeRPC(w, req.ID, nil, errPaymeOrderNotFound.withData("payment_id"))
		return
	}
	pay, err := p.Repo.GetPaymentByID(ctx, paymentID)
	if err != nil || pay == nil || pay.Provider != domain.ProviderPayme {
		writeRPC(w, req.ID, nil, errPaymeOrderNotFound.withData("payment_id"))
		return
	}
	if pay.AmountTiyin != params.Amount {
		writeRPC(w, req.ID, nil, errPaymeInvalidAmount)
		return
	}

	// Idempotency: if this provider tx already exists, return it
	existing, _ := p.Repo.GetPaymentByProviderTx(ctx, domain.ProviderPayme, params.ID)
	if existing != nil {
		if existing.ID != pay.ID {
			// same payme tx id but different order - not allowed
			writeRPC(w, req.ID, nil, errPaymeCantPerform)
			return
		}
		writeRPC(w, req.ID, map[string]any{
			"create_time": params.Time,
			"transaction": strconv.FormatInt(pay.ID, 10),
			"state":       1,
		}, nil)
		return
	}

	if pay.Status != domain.PaymentPending {
		writeRPC(w, req.ID, nil, errPaymeCantPerform)
		return
	}

	// Reserve: bind provider tx id and mark processing
	if err := p.Repo.SetPaymentProviderTxID(ctx, pay.ID, params.ID); err != nil {
		writeRPC(w, req.ID, nil, errPaymeCantPerform)
		return
	}
	_, _ = p.Repo.Pool.Exec(ctx, `UPDATE payments SET status='PROCESSING', updated_at=NOW() WHERE id=$1 AND status='PENDING'`, pay.ID)

	writeRPC(w, req.ID, map[string]any{
		"create_time": params.Time,
		"transaction": strconv.FormatInt(pay.ID, 10),
		"state":       1,
	}, nil)
}

type performTxParams struct {
	ID string `json:"id"`
}

func (p *Payme) performTransaction(ctx context.Context, w http.ResponseWriter, req rpcRequest) {
	var params performTxParams
	if err := json.Unmarshal(req.Params, &params); err != nil {
		writeRPC(w, req.ID, nil, &rpcError{Code: -32602, Message: "Invalid params"})
		return
	}
	pay, err := p.Repo.GetPaymentByProviderTx(ctx, domain.ProviderPayme, params.ID)
	if err != nil || pay == nil {
		writeRPC(w, req.ID, nil, errPaymeTxNotFound)
		return
	}
	if pay.Status == domain.PaymentCompleted {
		writeRPC(w, req.ID, map[string]any{
			"transaction":  strconv.FormatInt(pay.ID, 10),
			"perform_time": time.Now().UnixMilli(),
			"state":        2,
		}, nil)
		return
	}
	if pay.Status != domain.PaymentProcessing && pay.Status != domain.PaymentPending {
		writeRPC(w, req.ID, nil, errPaymeCantPerform)
		return
	}
	completed, err := p.Repo.CompletePayment(ctx, domain.ProviderPayme, params.ID)
	if err != nil {
		writeRPC(w, req.ID, nil, &rpcError{Code: -31008, Message: "Cannot perform", Data: err.Error()})
		return
	}
	performTime := time.Now().UnixMilli()
	_ = completed
	writeRPC(w, req.ID, map[string]any{
		"transaction":  strconv.FormatInt(pay.ID, 10),
		"perform_time": performTime,
		"state":        2,
	}, nil)
}

type cancelTxParams struct {
	ID     string `json:"id"`
	Reason int    `json:"reason"`
}

func (p *Payme) cancelTransaction(ctx context.Context, w http.ResponseWriter, req rpcRequest) {
	var params cancelTxParams
	if err := json.Unmarshal(req.Params, &params); err != nil {
		writeRPC(w, req.ID, nil, &rpcError{Code: -32602, Message: "Invalid params"})
		return
	}
	pay, err := p.Repo.GetPaymentByProviderTx(ctx, domain.ProviderPayme, params.ID)
	if err != nil || pay == nil {
		writeRPC(w, req.ID, nil, errPaymeTxNotFound)
		return
	}
	if pay.Status == domain.PaymentCompleted {
		// Payme allows cancel after perform in some cases (refund) - business decision; we reject here.
		writeRPC(w, req.ID, nil, errPaymeAlreadyPerformed)
		return
	}
	_ = p.Repo.CancelPayment(ctx, domain.ProviderPayme, params.ID, "payme_cancel:"+strconv.Itoa(params.Reason))
	writeRPC(w, req.ID, map[string]any{
		"transaction": strconv.FormatInt(pay.ID, 10),
		"cancel_time": time.Now().UnixMilli(),
		"state":       -1,
	}, nil)
}

func (p *Payme) checkTransaction(ctx context.Context, w http.ResponseWriter, req rpcRequest) {
	var params performTxParams
	if err := json.Unmarshal(req.Params, &params); err != nil {
		writeRPC(w, req.ID, nil, &rpcError{Code: -32602, Message: "Invalid params"})
		return
	}
	pay, err := p.Repo.GetPaymentByProviderTx(ctx, domain.ProviderPayme, params.ID)
	if err != nil || pay == nil {
		writeRPC(w, req.ID, nil, errPaymeTxNotFound)
		return
	}
	state := 1
	if pay.Status == domain.PaymentCompleted {
		state = 2
	}
	if pay.Status == domain.PaymentCancelled {
		state = -1
	}
	writeRPC(w, req.ID, map[string]any{
		"create_time":  pay.CreatedAt.UnixMilli(),
		"perform_time": 0,
		"cancel_time":  0,
		"transaction":  strconv.FormatInt(pay.ID, 10),
		"state":        state,
		"reason":       nil,
	}, nil)
}

func accountPaymentID(account map[string]any) (int64, error) {
	// we expect account.payment_id or account.order_id
	for _, k := range []string{"payment_id", "order_id"} {
		if v, ok := account[k]; ok {
			switch t := v.(type) {
			case string:
				return strconv.ParseInt(t, 10, 64)
			case float64:
				return int64(t), nil
			case json.Number:
				n, err := t.Int64()
				return n, err
			}
		}
	}
	return 0, errors.New("missing payment_id")
}

func writeRPC(w http.ResponseWriter, id any, result any, rpcErr *rpcError) {
	resp := rpcResponse{JSONRPC: "2.0", ID: id, Result: result, Error: rpcErr}
	_ = json.NewEncoder(w).Encode(resp)
}
