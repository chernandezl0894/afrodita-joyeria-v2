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

var (
	ErrChargeFailed = errors.New("payments: charge failed")
	Err3DSRequired  = errors.New("payments: 3DS authentication required")
)

// Authentication3DS carries the parameters returned by the Culqi3DS library.
type Authentication3DS struct {
	ECI                          string `json:"eci"`
	XID                          string `json:"xid"`
	CAVV                         string `json:"cavv"`
	ProtocolVersion              string `json:"protocolVersion"`
	DirectoryServerTransactionID string `json:"directoryServerTransactionId"`
}

type ChargeRequest struct {
	Amount      int64
	Currency    string
	Email       string
	SourceID    string
	Description string
	Metadata    map[string]string

	DeviceID    string
	FirstName   string
	LastName    string
	Phone       string
	Address     string
	City        string
	CountryCode string

	Authentication3DS *Authentication3DS
}

type Charge struct {
	ID         string
	Outcome    string
	Reference  string
	ActionCode string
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

	payload := map[string]any{
		"amount":        req.Amount,
		"currency_code": req.Currency,
		"email":         req.Email,
		"source_id":     req.SourceID,
		"description":   req.Description,
		"metadata":      req.Metadata,
	}

	if antifraud := antifraudDetails(req); len(antifraud) > 0 {
		payload["antifraud_details"] = antifraud
	}

	if req.Authentication3DS != nil {
		payload["authentication_3DS"] = map[string]string{
			"eci":                          req.Authentication3DS.ECI,
			"xid":                          req.Authentication3DS.XID,
			"cavv":                         req.Authentication3DS.CAVV,
			"protocolVersion":              req.Authentication3DS.ProtocolVersion,
			"directoryServerTransactionId": req.Authentication3DS.DirectoryServerTransactionID,
		}
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return Charge{}, fmt.Errorf("payments: encode charge: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.baseURL+"/v2/charges",
		bytes.NewReader(body),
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
		ID         string `json:"id"`
		Reference  string `json:"reference_code"`
		ActionCode string `json:"action_code"`
		Outcome    struct {
			Type string `json:"type"`
		} `json:"outcome"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return Charge{}, fmt.Errorf("%w: decode: %v", ErrChargeFailed, err)
	}

	switch strings.ToUpper(decoded.ActionCode) {
	case "REVIEW", "AUTENTICAR":
		return Charge{}, Err3DSRequired
	}

	if decoded.ID == "" {
		return Charge{}, fmt.Errorf("%w: missing charge id", ErrChargeFailed)
	}
	if decoded.Outcome.Type != "" && decoded.Outcome.Type != "venta_exitosa" {
		return Charge{}, fmt.Errorf("%w: outcome %s", ErrChargeFailed, decoded.Outcome.Type)
	}

	return Charge{
		ID:         decoded.ID,
		Outcome:    decoded.Outcome.Type,
		Reference:  decoded.Reference,
		ActionCode: decoded.ActionCode,
	}, nil
}

func antifraudDetails(req ChargeRequest) map[string]any {
	details := make(map[string]any)
	if value := strings.TrimSpace(req.DeviceID); value != "" {
		details["device_finger_print_id"] = value
	}
	if value := strings.TrimSpace(req.FirstName); value != "" {
		details["first_name"] = value
	}
	if value := strings.TrimSpace(req.LastName); value != "" {
		details["last_name"] = value
	}
	if value := strings.TrimSpace(req.Phone); value != "" {
		details["phone_number"] = value
	}
	if value := strings.TrimSpace(req.Address); value != "" {
		details["address"] = value
	}
	if value := strings.TrimSpace(req.City); value != "" {
		details["address_city"] = value
	}
	if len(details) == 0 {
		return nil
	}
	country := strings.TrimSpace(req.CountryCode)
	if country == "" {
		country = "PE"
	}
	details["country_code"] = country
	return details
}
