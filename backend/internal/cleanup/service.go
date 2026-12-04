package cleanup

import (
	"context"
	"log/slog"
	"time"

	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/mainstore"
	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/orders"
)

type Repository interface {
	ListStale(ctx context.Context, pendingBefore, reservedBefore time.Time) ([]orders.Order, error)
	ListSyncFailed(ctx context.Context, before time.Time) ([]orders.Order, error)
	Update(ctx context.Context, order orders.Order) error
}

type MainStore interface {
	CancelOrder(ctx context.Context, externalOrderID string, payload mainstore.CancelOrderRequest) (mainstore.RemoteOrder, error)
	ConfirmPayment(ctx context.Context, externalOrderID string, payload mainstore.PaymentRequest) (mainstore.RemoteOrder, error)
}

type Service struct {
	repo        Repository
	store       MainStore
	logger      *slog.Logger
	now         func() time.Time
	pendingAge  time.Duration
	reservedAge time.Duration
}

func NewService(
	repo Repository,
	store MainStore,
	logger *slog.Logger,
	pendingAge time.Duration,
	reservedAge time.Duration,
) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{
		repo:        repo,
		store:       store,
		logger:      logger,
		now:         func() time.Time { return time.Now().UTC() },
		pendingAge:  pendingAge,
		reservedAge: reservedAge,
	}
}

// Run cancels abandoned pending orders and releases expired reservations.
func (s *Service) Run(ctx context.Context) error {
	now := s.now()
	stale, err := s.repo.ListStale(ctx, now.Add(-s.pendingAge), now.Add(-s.reservedAge))
	if err != nil {
		return err
	}

	cancelled := 0
	for _, order := range stale {
		switch order.Status {
		case orders.StatusReserved:
			if _, err := s.store.CancelOrder(ctx, order.ID, mainstore.CancelOrderRequest{
				Note: "Abandoned checkout cleanup",
			}); err != nil {
				s.logger.Warn("cleanup.cancel_failed", "order_id", order.ID, "status", order.Status, "error", err)
				continue
			}
		case orders.StatusPendingPayment:
			// No remote order exists yet.
		default:
			continue
		}

		order.Status = orders.StatusCancelled
		order.PaymentStatus = "cancelled"
		order.UpdatedAt = now
		if err := s.repo.Update(ctx, order); err != nil {
			s.logger.Warn("cleanup.update_failed", "order_id", order.ID, "error", err)
			continue
		}
		cancelled++
	}

	s.logger.Info("cleanup.completed", "stale", len(stale), "cancelled", cancelled)

	s.reconcileSyncFailed(ctx, now)
	return nil
}

func (s *Service) reconcileSyncFailed(ctx context.Context, now time.Time) {
	failed, err := s.repo.ListSyncFailed(ctx, now.Add(-5*time.Minute))
	if err != nil {
		s.logger.Warn("cleanup.sync_failed_list_error", "error", err)
		return
	}

	reconciled := 0
	for _, order := range failed {
		if order.CulqiChargeID == "" {
			s.logger.Warn("cleanup.sync_failed_missing_charge", "order_id", order.ID)
			continue
		}

		if _, err := s.store.ConfirmPayment(ctx, order.ID, mainstore.PaymentRequest{
			PaymentStatus:    "paid",
			PaymentReference: order.CulqiChargeID,
			PaidAt:           order.UpdatedAt.UTC().Format(time.RFC3339),
		}); err != nil {
			s.logger.Warn("cleanup.sync_retry_failed", "order_id", order.ID, "error", err)
			continue
		}

		order.Status = orders.StatusSynced
		order.PaymentStatus = "paid"
		order.UpdatedAt = now
		if err := s.repo.Update(ctx, order); err != nil {
			s.logger.Warn("cleanup.sync_update_failed", "order_id", order.ID, "error", err)
			continue
		}
		reconciled++
	}

	if len(failed) > 0 {
		s.logger.Info("cleanup.sync_reconciled", "found", len(failed), "reconciled", reconciled)
	}
}
