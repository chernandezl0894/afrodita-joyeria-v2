package ecshop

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
)

var ErrComplaintsNotConfigured = errors.New("ecshop complaints: not configured")

// ComplaintRequest is the payload accepted by the EC Shop complaints API.
type ComplaintRequest struct {
	Source                       string `json:"source,omitempty"`
	CustomerName                 string `json:"customerName"`
	CustomerFatherLastName       string `json:"customerFatherLastName"`
	CustomerMotherLastName       string `json:"customerMotherLastName"`
	CustomerIdentificationType   string `json:"customerIdentificationType"`
	CustomerIdentificationNumber string `json:"customerIdentificationNumber"`
	CustomerAddress              string `json:"customerAddress"`
	CustomerEmail                string `json:"customerEmail"`
	CustomerPhone                string `json:"customerPhone"`
	GuardianFullname             string `json:"guardianFullname,omitempty"`
	GuardianIdentificationType   string `json:"guardianIdentificationType,omitempty"`
	GuardianIdentificationNumber string `json:"guardianIdentificationNumber,omitempty"`
	GuardianEmail                string `json:"guardianEmail,omitempty"`
	GuardianPhone                string `json:"guardianPhone,omitempty"`
	GuardianAddress              string `json:"guardianAddress,omitempty"`
	ReclaimedAmount              string `json:"reclaimedAmount"`
	ContractedGoodType           string `json:"contractedGoodType"`
	Description                  string `json:"description"`
	ClaimType                    string `json:"claimType"`
	ClaimDetail                  string `json:"claimDetail"`
	ClaimOrden                   string `json:"claimOrden"`
}

type ComplaintResult struct {
	UUID      string `json:"uuid"`
	Source    string `json:"source"`
	ClaimType string `json:"claim_type"`
}

// UpstreamError describes a non-2xx response from EC Shop.
type UpstreamError struct {
	Status  int
	Message string
}

func (e *UpstreamError) Error() string {
	return fmt.Sprintf("ecshop complaints: upstream status %d: %s", e.Status, e.Message)
}

type ComplaintsClient struct {
	endpoint string
	token    string
	http     *http.Client
}

func NewComplaintsClient(endpoint, token string, httpClient *http.Client) *ComplaintsClient {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}
	return &ComplaintsClient{
		endpoint: strings.TrimSpace(endpoint),
		token:    strings.TrimSpace(token),
		http:     httpClient,
	}
}

// Create forwards a complaint to EC Shop. The source is always afrodita.
func (c *ComplaintsClient) Create(ctx context.Context, req ComplaintRequest) (ComplaintResult, error) {
	if c.endpoint == "" || c.token == "" {
		return ComplaintResult{}, ErrComplaintsNotConfigured
	}

	req.Source = "afrodita"
	body, err := json.Marshal(req)
	if err != nil {
		return ComplaintResult{}, fmt.Errorf("ecshop complaints: encode: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return ComplaintResult{}, fmt.Errorf("ecshop complaints: request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	httpReq.Header.Set("X-Complaints-Token", c.token)

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return ComplaintResult{}, fmt.Errorf("ecshop complaints: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return ComplaintResult{}, &UpstreamError{Status: resp.StatusCode, Message: strings.TrimSpace(string(raw))}
	}

	var decoded struct {
		Data ComplaintResult `json:"data"`
	}
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return ComplaintResult{}, fmt.Errorf("ecshop complaints: decode: %w", err)
	}
	if decoded.Data.UUID == "" {
		return ComplaintResult{}, errors.New("ecshop complaints: missing uuid")
	}
	return decoded.Data, nil
}
