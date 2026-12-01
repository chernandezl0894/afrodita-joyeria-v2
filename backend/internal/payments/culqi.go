package payments

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"
)

var ErrChargeFailed = errors.New("payments: charge failed")

type ChargeRequest struct {
	Amount      int64
	Currency    string
	Email       string
	SourceID    string
	Description string
	Metadata    map[string]string
}

type Charge struct {
	ID        string
	Outcome   string
	Reference string
}

type Client interface {
	Charge(ctx context.Context, req ChargeRequest) (Charge, error)
}

type CulqiClient struct {
	baseURL   string
	secretKey string
	fake      bool
	http      *http.Client
}

func NewCulqi(baseURL, secretKey string, fake bool) *CulqiClient {
	return &CulqiClient{
		baseURL:   strings.TrimRight(baseURL, "/"),
		secretKey: secretKey,
		fake:      fake,
		http:      &http.Client{Timeout: 15 * time.Second},
	}
}

func (c *CulqiClient) Charge(ctx context.Context, req ChargeRequest) (Charge, error) {
	if c.fake {
		id := "chr_test_" + ulid.Make().String()
		return Charge{ID: id, Outcome: "venta_exitosa", Reference: id}, nil
	}

	if c.secretKey == "" {
		return Charge{}, errors.New("payments: missing Culqi secret key")
	}

	payload, err := json.Marshal(map[string]any{
		"amount":        req.Amount,
		"currency_code": req.Currency,
		"email":         req.Email,
		"source_id":     req.SourceID,
		"description":   req.Description,
		"metadata":      req.Metadata,
	})
	if err != nil {
		return Charge{}, fmt.Errorf("payments: encode charge: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.baseURL+"/v2/charges",
		bytes.NewReader(payload),
	)
	if err != nil {
		return Charge{}, fmt.Errorf("payments: build request: %w", err)
	}
	httpReq.Header.Set("Authorization", "Bearer "+c.secretKey)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return Charge{}, fmt.Errorf("%w: %v", ErrChargeFailed, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return Charge{}, fmt.Errorf("%w: %s", ErrChargeFailed, strings.TrimSpace(string(raw)))
	}

	var decoded struct {
		ID        string `json:"id"`
		Reference string `json:"reference_code"`
		Outcome   struct {
			Type string `json:"type"`
		} `json:"outcome"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return Charge{}, fmt.Errorf("%w: decode: %v", ErrChargeFailed, err)
	}

	if decoded.Outcome.Type != "" && decoded.Outcome.Type != "venta_exitosa" {
		return Charge{}, fmt.Errorf("%w: outcome %s", ErrChargeFailed, decoded.Outcome.Type)
	}

	return Charge{ID: decoded.ID, Outcome: decoded.Outcome.Type, Reference: decoded.Reference}, nil
}
