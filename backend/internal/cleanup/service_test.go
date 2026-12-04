package cleanup

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/mainstore"
	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/orders"
)

type fakeRepo struct {
	orders     []orders.Order
	syncFailed []orders.Order
	updated    []orders.Order
}

func (f *fakeRepo) ListStale(context.Context, time.Time, time.Time) ([]orders.Order, error) {
	return f.orders, nil
}

func (f *fakeRepo) ListSyncFailed(context.Context, time.Time) ([]orders.Order, error) {
	return f.syncFailed, nil
}

func (f *fakeRepo) Update(_ context.Context, order orders.Order) error {
	f.updated = append(f.updated, order)
	return nil
}

type fakeStore struct {
	cancelled  []string
	confirmed  []string
	err        error
	confirmErr error
}

func (f *fakeStore) CancelOrder(_ context.Context, externalOrderID string, _ mainstore.CancelOrderRequest) (mainstore.RemoteOrder, error) {
	if f.err != nil {
		return mainstore.RemoteOrder{}, f.err
	}
	f.cancelled = append(f.cancelled, externalOrderID)
	return mainstore.RemoteOrder{}, nil
}

func (f *fakeStore) ConfirmPayment(_ context.Context, externalOrderID string, _ mainstore.PaymentRequest) (mainstore.RemoteOrder, error) {
	if f.confirmErr != nil {
		return mainstore.RemoteOrder{}, f.confirmErr
	}
	f.confirmed = append(f.confirmed, externalOrderID)
	return mainstore.RemoteOrder{}, nil
}

func newService(repo *fakeRepo, store *fakeStore) *Service {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewService(repo, store, logger, 24*time.Hour, 2*time.Hour)
}

func TestRun_CancelsPendingAndReservedOrders(t *testing.T) {
	repo := &fakeRepo{orders: []orders.Order{
		{ID: "pending-1", Status: orders.StatusPendingPayment, PaymentStatus: "unpaid"},
		{ID: "reserved-1", Status: orders.StatusReserved, PaymentStatus: "unpaid"},
	}}
	store := &fakeStore{}
	service := newService(repo, store)

	if err := service.Run(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(store.cancelled) != 1 || store.cancelled[0] != "reserved-1" {
		t.Fatalf("expected reserved order cancellation, got %+v", store.cancelled)
	}
	if len(repo.updated) != 2 {
		t.Fatalf("expected two updated orders, got %d", len(repo.updated))
	}
	for _, order := range repo.updated {
		if order.Status != orders.StatusCancelled || order.PaymentStatus != "cancelled" {
			t.Fatalf("unexpected order status: %+v", order)
		}
	}
}

func TestRun_ReconcilesSyncFailedOrders(t *testing.T) {
	repo := &fakeRepo{syncFailed: []orders.Order{
		{ID: "failed-1", Status: orders.StatusSyncFailed, PaymentStatus: "paid", CulqiChargeID: "chr_1"},
	}}
	store := &fakeStore{}
	service := newService(repo, store)

	if err := service.Run(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(store.confirmed) != 1 || store.confirmed[0] != "failed-1" {
		t.Fatalf("expected sync retry, got %+v", store.confirmed)
	}
	if len(repo.updated) != 1 || repo.updated[0].Status != orders.StatusSynced {
		t.Fatalf("expected synced order, got %+v", repo.updated)
	}
}

func TestRun_KeepsSyncFailedOrderWhenRetryFails(t *testing.T) {
	repo := &fakeRepo{syncFailed: []orders.Order{
		{ID: "failed-1", Status: orders.StatusSyncFailed, PaymentStatus: "paid", CulqiChargeID: "chr_1"},
	}}
	store := &fakeStore{confirmErr: errors.New("main store unavailable")}
	service := newService(repo, store)

	if err := service.Run(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(repo.updated) != 0 {
		t.Fatalf("expected no local update, got %+v", repo.updated)
	}
}

func TestRun_KeepsReservedOrderWhenRemoteCancelFails(t *testing.T) {
	repo := &fakeRepo{orders: []orders.Order{
		{ID: "reserved-1", Status: orders.StatusReserved, PaymentStatus: "unpaid"},
	}}
	store := &fakeStore{err: errors.New("main store unavailable")}
	service := newService(repo, store)

	if err := service.Run(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(repo.updated) != 0 {
		t.Fatalf("expected no local update, got %+v", repo.updated)
	}
}
