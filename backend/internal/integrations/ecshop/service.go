package ecshop

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/orders"
)

var (
	ErrNotConfigured    = errors.New("ecshop webhook: not configured")
	ErrInvalidSignature = errors.New("ecshop webhook: invalid signature")
	ErrInvalidPayload   = errors.New("ecshop webhook: invalid payload")
)

// RefundPayload is the status notification sent by EC Shop.
type RefundPayload struct {
	ExternalOrderID string `json:"external_order_id"`
	OrderNumber     string `json:"order_number"`
	CulqiChargeID   string `json:"culqi_charge_id"`
	PaymentStatus   string `json:"payment_status"`
	RefundID        string `json:"refund_id"`
	RefundAmount    int64  `json:"refund_amount"`
	OccurredAt      string `json:"occurred_at"`
}

// Service verifies and applies EC Shop order status notifications.
type Service struct {
	repo    orders.Repository
	secret  string
	logger  *slog.Logger
	now     func() time.Time
	maxSkew time.Duration
}

func NewService(repo orders.Repository, secret string, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{
		repo:    repo,
		secret:  strings.TrimSpace(secret),
		logger:  logger,
		now:     func() time.Time { return time.Now().UTC() },
		maxSkew: 5 * time.Minute,
	}
}

// Handle validates the HMAC signature and marks the local order as refunded.
func (s *Service) Handle(ctx context.Context, body []byte, timestamp, signature string) error {
	if s.secret == "" {
		return ErrNotConfigured
	}
	if !s.validSignature(body, timestamp, signature) {
		return ErrInvalidSignature
	}

	var payload RefundPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidPayload, err)
	}

	payload.ExternalOrderID = strings.TrimSpace(payload.ExternalOrderID)
	payload.PaymentStatus = strings.ToLower(strings.TrimSpace(payload.PaymentStatus))
	if payload.ExternalOrderID == "" || payload.PaymentStatus != "refunded" {
		return ErrInvalidPayload
	}

	order, err := s.repo.GetByID(ctx, payload.ExternalOrderID)
	if err != nil {
		return err
	}

	if order.Status == orders.StatusRefunded {
		return nil
	}

	now := s.now()
	order.Status = orders.StatusRefunded
	order.PaymentStatus = "refunded"
	order.RefundID = strings.TrimSpace(payload.RefundID)
	order.RefundedAt = &now
	order.UpdatedAt = now
	if order.CulqiChargeID == "" {
		order.CulqiChargeID = strings.TrimSpace(payload.CulqiChargeID)
	}

	if err := s.repo.Update(ctx, order); err != nil {
		return err
	}

	s.logger.Info("ecshop.refund.applied",
		"order_id", order.ID,
		"order_number", payload.OrderNumber,
		"refund_id", order.RefundID,
		"culqi_charge_id", order.CulqiChargeID,
	)
	return nil
}

func (s *Service) validSignature(body []byte, timestamp, signature string) bool {
	timestamp = strings.TrimSpace(timestamp)
	signature = strings.ToLower(strings.TrimSpace(signature))
	if timestamp == "" || signature == "" {
		return false
	}

	unix, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return false
	}
	if s.maxSkew > 0 {
		drift := s.now().Unix() - unix
		if drift < 0 {
			drift = -drift
		}
		if drift > int64(s.maxSkew.Seconds()) {
			return false
		}
	}

	mac := hmac.New(sha256.New, []byte(s.secret))
	mac.Write([]byte(timestamp))
	mac.Write([]byte("."))
	mac.Write(body)
	expected := hex.EncodeToString(mac.Sum(nil))

	return hmac.Equal([]byte(expected), []byte(signature))
}
