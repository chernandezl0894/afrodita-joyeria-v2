package checkout

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"testing"

	"github.com/aws/aws-lambda-go/events"

	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/orders"
)

func workerEvent(t *testing.T, message PaymentConfirmationMessage, attempts string) events.SQSEvent {
	t.Helper()
	body, err := json.Marshal(message)
	if err != nil {
		t.Fatalf("marshal message: %v", err)
	}
	attributes := map[string]string{}
	if attempts != "" {
		attributes["ApproximateReceiveCount"] = attempts
	}
	return events.SQSEvent{Records: []events.SQSMessage{{Body: string(body), Attributes: attributes}}}
}

func newWorker(store *fakeStore, repo *fakeRepo) *PaymentWorker {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewPaymentWorker(store, repo, logger, 5)
}

func TestPaymentWorker_ConfirmsAndMarksSynced(t *testing.T) {
	order := orders.Order{
		ID:            "order-worker",
		PublicToken:   "token-worker",
		Status:        orders.StatusPaid,
		PaymentStatus: "paid",
		CulqiChargeID: "chr_worker",
	}
	repo := &fakeRepo{order: order}
	store := &fakeStore{}
	worker := newWorker(store, repo)

	err := worker.HandleSQS(context.Background(), workerEvent(t, PaymentConfirmationMessage{
		OrderID: "order-worker", OrderToken: "token-worker", ChargeID: "chr_worker",
	}, "1"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if store.confirmed != 1 {
		t.Fatalf("expected one confirmation, got %d", store.confirmed)
	}
	if repo.order.Status != orders.StatusSynced {
		t.Fatalf("expected synced order, got %s", repo.order.Status)
	}
}

func TestPaymentWorker_MarksSyncFailedAfterMaxAttempts(t *testing.T) {
	order := orders.Order{
		ID:            "order-failed",
		PublicToken:   "token-failed",
		Status:        orders.StatusPaid,
		PaymentStatus: "paid",
		CulqiChargeID: "chr_failed",
	}
	repo := &fakeRepo{order: order}
	store := &fakeStore{paymentErr: context.DeadlineExceeded}
	worker := newWorker(store, repo)

	err := worker.HandleSQS(context.Background(), workerEvent(t, PaymentConfirmationMessage{
		OrderID: "order-failed", OrderToken: "token-failed", ChargeID: "chr_failed",
	}, "5"))
	if err == nil {
		t.Fatal("expected an error so SQS sends the message to the DLQ")
	}
	if repo.order.Status != orders.StatusSyncFailed {
		t.Fatalf("expected sync_failed, got %s", repo.order.Status)
	}
}

func TestPaymentWorker_SkipsAlreadySyncedOrders(t *testing.T) {
	order := orders.Order{
		ID:          "order-synced",
		PublicToken: "token-synced",
		Status:      orders.StatusSynced,
	}
	repo := &fakeRepo{order: order}
	store := &fakeStore{}
	worker := newWorker(store, repo)

	if err := worker.HandleSQS(context.Background(), workerEvent(t, PaymentConfirmationMessage{
		OrderID: "order-synced", OrderToken: "token-synced", ChargeID: "chr_synced",
	}, "1")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if store.confirmed != 0 {
		t.Fatalf("expected no confirmation, got %d", store.confirmed)
	}
}
