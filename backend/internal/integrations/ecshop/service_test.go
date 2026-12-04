package ecshop

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"strconv"
	"testing"
	"time"

	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/orders"
)

type fakeRepo struct {
	order   orders.Order
	updated bool
}

func (f *fakeRepo) Create(context.Context, orders.Order) error { return nil }

func (f *fakeRepo) GetByID(_ context.Context, id string) (orders.Order, error) {
	if f.order.ID != id {
		return orders.Order{}, orders.ErrNotFound
	}
	return f.order, nil
}

func (f *fakeRepo) GetByToken(_ context.Context, token string) (orders.Order, error) {
	if f.order.PublicToken != token {
		return orders.Order{}, orders.ErrNotFound
	}
	return f.order, nil
}

func (f *fakeRepo) Update(_ context.Context, order orders.Order) error {
	f.order = order
	f.updated = true
	return nil
}

func newTestService(repo *fakeRepo) *Service {
	return NewService(repo, "test-secret", slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func sign(secret, timestamp string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp))
	mac.Write([]byte("."))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

func TestHandle_MarksOrderAsRefunded(t *testing.T) {
	repo := &fakeRepo{order: orders.Order{
		ID:            "order-1",
		PublicToken:   "token-1",
		Status:        orders.StatusSynced,
		PaymentStatus: "paid",
		CulqiChargeID: "chr_live_1",
	}}
	service := newTestService(repo)
	body, _ := json.Marshal(RefundPayload{
		ExternalOrderID: "order-1",
		OrderNumber:     "AF-1",
		CulqiChargeID:   "chr_live_1",
		PaymentStatus:   "refunded",
		RefundID:        "refund-1",
	})
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)

	if err := service.Handle(context.Background(), body, timestamp, sign("test-secret", timestamp, body)); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.order.Status != orders.StatusRefunded || repo.order.PaymentStatus != "refunded" {
		t.Fatalf("unexpected order: %+v", repo.order)
	}
	if repo.order.RefundID != "refund-1" || repo.order.RefundedAt == nil {
		t.Fatalf("unexpected refund fields: %+v", repo.order)
	}
}

func TestHandle_RejectsInvalidSignature(t *testing.T) {
	repo := &fakeRepo{order: orders.Order{ID: "order-1", Status: orders.StatusSynced}}
	service := newTestService(repo)
	body := []byte(`{"external_order_id":"order-1","payment_status":"refunded"}`)
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)

	err := service.Handle(context.Background(), body, timestamp, "bad-signature")
	if !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("expected ErrInvalidSignature, got %v", err)
	}
	if repo.updated {
		t.Fatal("order must not be updated with an invalid signature")
	}
}

func TestHandle_IsIdempotent(t *testing.T) {
	repo := &fakeRepo{order: orders.Order{
		ID:            "order-1",
		Status:        orders.StatusRefunded,
		PaymentStatus: "refunded",
	}}
	service := newTestService(repo)
	body, _ := json.Marshal(RefundPayload{
		ExternalOrderID: "order-1",
		PaymentStatus:   "refunded",
	})
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)

	if err := service.Handle(context.Background(), body, timestamp, sign("test-secret", timestamp, body)); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.updated {
		t.Fatal("already refunded orders must not be updated again")
	}
}

func TestHandle_RejectsMissingOrder(t *testing.T) {
	repo := &fakeRepo{}
	service := newTestService(repo)
	body := []byte(`{"external_order_id":"missing","payment_status":"refunded"}`)
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)

	err := service.Handle(context.Background(), body, timestamp, sign("test-secret", timestamp, body))
	if !errors.Is(err, orders.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestHandle_RejectsUnconfiguredSecret(t *testing.T) {
	service := NewService(&fakeRepo{}, "", nil)
	err := service.Handle(context.Background(), []byte(`{}`), "1", "sig")
	if !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("expected ErrNotConfigured, got %v", err)
	}
}
