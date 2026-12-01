package checkout

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/aws/aws-lambda-go/events"

	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/mainstore"
	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/orders"
)

// PaymentStore confirms a paid order in the main store.
type PaymentStore interface {
	ConfirmPayment(ctx context.Context, externalOrderID string, payload mainstore.PaymentRequest) (mainstore.RemoteOrder, error)
}

// PaymentWorker consumes payment confirmation messages from SQS.
type PaymentWorker struct {
	store       PaymentStore
	repo        orders.Repository
	logger      *slog.Logger
	maxAttempts int
	now         func() time.Time
}

// NewPaymentWorker builds the SQS payment confirmation worker.
func NewPaymentWorker(store PaymentStore, repo orders.Repository, logger *slog.Logger, maxAttempts int) *PaymentWorker {
	if logger == nil {
		logger = slog.Default()
	}
	if maxAttempts < 1 {
		maxAttempts = 5
	}
	return &PaymentWorker{
		store:       store,
		repo:        repo,
		logger:      logger,
		maxAttempts: maxAttempts,
		now:         func() time.Time { return time.Now().UTC() },
	}
}

// HandleSQS processes a batch of SQS records. The event source uses a batch
// size of 1, so returning an error retries the message.
func (w *PaymentWorker) HandleSQS(ctx context.Context, event events.SQSEvent) error {
	for _, record := range event.Records {
		if err := w.handleRecord(ctx, record); err != nil {
			return err
		}
	}
	return nil
}

func (w *PaymentWorker) handleRecord(ctx context.Context, record events.SQSMessage) error {
	var message PaymentConfirmationMessage
	if err := json.Unmarshal([]byte(record.Body), &message); err != nil {
		return fmt.Errorf("checkout worker: decode message: %w", err)
	}
	if message.OrderToken == "" {
		return fmt.Errorf("checkout worker: missing order token")
	}

	order, err := w.repo.GetByToken(ctx, message.OrderToken)
	if errors.Is(err, orders.ErrNotFound) {
		w.logger.Warn("checkout.worker.order_not_found", "order_token", message.OrderToken)
		return nil
	}
	if err != nil {
		return fmt.Errorf("checkout worker: load order: %w", err)
	}

	switch order.Status {
	case orders.StatusSynced:
		return nil
	case orders.StatusPaid, orders.StatusSyncFailed:
		// Continue: it still needs confirmation in the main store.
	default:
		w.logger.Info("checkout.worker.skipped", "order_id", order.ID, "status", order.Status)
		return nil
	}

	chargeID := message.ChargeID
	if chargeID == "" {
		chargeID = order.CulqiChargeID
	}
	if chargeID == "" {
		return fmt.Errorf("checkout worker: missing charge id for order %s", order.ID)
	}

	paidAt := message.PaidAt
	if paidAt == "" {
		paidAt = w.now().Format(time.RFC3339)
	}

	if _, err := w.store.ConfirmPayment(ctx, order.ID, mainstore.PaymentRequest{
		PaymentStatus:    "paid",
		PaymentReference: chargeID,
		PaidAt:           paidAt,
	}); err != nil {
		attempts := receiveCount(record)
		if attempts >= w.maxAttempts {
			order.Status = orders.StatusSyncFailed
			order.UpdatedAt = w.now()
			_ = w.repo.Update(ctx, order)
			w.logger.Error(
				"checkout.worker.sync_failed",
				"order_id", order.ID,
				"attempts", attempts,
				"error", err,
			)
		} else {
			w.logger.Warn(
				"checkout.worker.retry",
				"order_id", order.ID,
				"attempts", attempts,
				"error", err,
			)
		}
		return fmt.Errorf("checkout worker: confirm payment: %w", err)
	}

	order.Status = orders.StatusSynced
	order.PaymentStatus = "paid"
	order.UpdatedAt = w.now()
	if err := w.repo.Update(ctx, order); err != nil {
		return fmt.Errorf("checkout worker: update order: %w", err)
	}

	w.logger.Info("checkout.worker.synced", "order_id", order.ID)
	return nil
}

func receiveCount(record events.SQSMessage) int {
	raw := record.Attributes["ApproximateReceiveCount"]
	count, err := strconv.Atoi(raw)
	if err != nil || count < 1 {
		return 1
	}
	return count
}
