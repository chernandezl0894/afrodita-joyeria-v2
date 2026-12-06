package checkout

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/catalog"
	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/mainstore"
	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/orders"
	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/payments"
)

type fakeStore struct {
	batch      []mainstore.InventoryBatch
	province   mainstore.Province
	createErr  error
	paymentErr error
	created    int
	cancelled  bool
	confirmed  int
}

func (f *fakeStore) GetInventoryBatch(context.Context, []int64) ([]mainstore.InventoryBatch, error) {
	return f.batch, nil
}

func (f *fakeStore) GetProvince(context.Context, int64) (mainstore.Province, error) {
	return f.province, nil
}

func (f *fakeStore) CreateOrder(context.Context, mainstore.CreateOrderRequest) (mainstore.RemoteOrder, error) {
	f.created++
	if f.createErr != nil {
		return mainstore.RemoteOrder{}, f.createErr
	}
	return mainstore.RemoteOrder{ID: 123}, nil
}

func (f *fakeStore) ConfirmPayment(context.Context, string, mainstore.PaymentRequest) (mainstore.RemoteOrder, error) {
	f.confirmed++
	return mainstore.RemoteOrder{}, f.paymentErr
}

func (f *fakeStore) CancelOrder(context.Context, string, mainstore.CancelOrderRequest) (mainstore.RemoteOrder, error) {
	f.cancelled = true
	return mainstore.RemoteOrder{}, nil
}

type fakeCatalog struct {
	variant catalog.Variant
	product catalog.Product
}

func (f *fakeCatalog) GetVariant(context.Context, int64) (catalog.Variant, catalog.Product, error) {
	return f.variant, f.product, nil
}

type fakeRepo struct {
	order   orders.Order
	created bool
	updates []orders.Order
}

func (f *fakeRepo) Create(_ context.Context, order orders.Order) error {
	f.order = order
	f.created = true
	return nil
}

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
	f.updates = append(f.updates, order)
	return nil
}

type fakePayments struct {
	charge   payments.Charge
	err      error
	calls    int
	onCharge func(payments.ChargeRequest) (payments.Charge, error)
}

func (f *fakePayments) Charge(_ context.Context, req payments.ChargeRequest) (payments.Charge, error) {
	f.calls++
	if f.onCharge != nil {
		return f.onCharge(req)
	}
	return f.charge, f.err
}

func newService(store *fakeStore, cat *fakeCatalog, repo *fakeRepo, pay *fakePayments) *Service {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewService(store, cat, repo, pay, false, logger)
}

func newDryRunService(store *fakeStore, cat *fakeCatalog, repo *fakeRepo, pay *fakePayments) *Service {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewService(store, cat, repo, pay, true, logger)
}

func TestPrepare_WhenStockIsInsufficient_ReturnsStockError(t *testing.T) {
	store := &fakeStore{
		batch:    []mainstore.InventoryBatch{{VariantID: 1, SKU: "SKU-1", StockAvailable: 1, Price: 1000}},
		province: mainstore.Province{ID: 1501, ShippingPrice: "10.00", IsActive: true},
	}
	service := newService(store, &fakeCatalog{}, &fakeRepo{}, &fakePayments{})

	_, err := service.Prepare(context.Background(), PrepareInput{
		Items:    []ItemInput{{VariantID: 1, Quantity: 2}},
		Customer: orders.Customer{Email: "buyer@example.com"},
		Shipping: orders.Shipping{ProvinceID: 1501},
	})

	var stockErr *StockError
	if !errors.As(err, &stockErr) {
		t.Fatalf("expected StockError, got %v", err)
	}
	if stockErr.Available != 1 || stockErr.Requested != 2 {
		t.Fatalf("unexpected stock error: %+v", stockErr)
	}
}

func TestPrepare_CreatesPendingOrderWithShipping(t *testing.T) {
	store := &fakeStore{
		batch:    []mainstore.InventoryBatch{{VariantID: 1, SKU: "SKU-1", StockAvailable: 5, Price: 1000}},
		province: mainstore.Province{ID: 1501, ShippingPrice: "10.00", IsActive: true},
	}
	cat := &fakeCatalog{
		variant: catalog.Variant{ID: 1, Image: "https://example.test/a.png"},
		product: catalog.Product{ID: 1, Name: "Anillo"},
	}
	repo := &fakeRepo{}
	service := newService(store, cat, repo, &fakePayments{})

	prep, err := service.Prepare(context.Background(), PrepareInput{
		Items:    []ItemInput{{VariantID: 1, Quantity: 2}},
		Customer: orders.Customer{Email: "buyer@example.com"},
		Shipping: orders.Shipping{ProvinceID: 1501},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !repo.created || repo.order.Status != orders.StatusPendingPayment {
		t.Fatalf("expected pending order, got %+v", repo.order)
	}
	if repo.order.GrandTotal != 3000 {
		t.Fatalf("expected grand total 3000, got %d", repo.order.GrandTotal)
	}
	if prep.OrderToken == "" || prep.Amount != 3000 {
		t.Fatalf("unexpected preparation: %+v", prep)
	}
}

func TestConfirm_ChargesAndSyncs(t *testing.T) {
	order := orders.Order{
		ID:            "order-1",
		PublicToken:   "token-1",
		Status:        orders.StatusPendingPayment,
		PaymentStatus: "unpaid",
		Currency:      "PEN",
		GrandTotal:    3000,
		Customer:      orders.Customer{Email: "buyer@example.com"},
		Items:         []orders.Item{{SKU: "SKU-1", Quantity: 1, UnitPrice: 3000}},
	}
	repo := &fakeRepo{order: order}
	store := &fakeStore{}
	pay := &fakePayments{charge: payments.Charge{ID: "chr_test_1"}}
	service := newService(store, &fakeCatalog{}, repo, pay)

	confirmation, err := service.Confirm(context.Background(), ConfirmInput{OrderToken: "token-1", SourceID: "src-1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if confirmation.Status != orders.StatusSynced || confirmation.PaymentStatus != "paid" {
		t.Fatalf("unexpected confirmation: %+v", confirmation)
	}
	if repo.order.Status != orders.StatusSynced || repo.order.CulqiChargeID != "chr_test_1" {
		t.Fatalf("unexpected stored order: %+v", repo.order)
	}
	if store.cancelled {
		t.Fatal("order should not be cancelled")
	}
}

func TestConfirm_When3DSRequired_KeepsReservationAndRetries(t *testing.T) {
	order := orders.Order{
		ID:            "order-3ds",
		PublicToken:   "token-3ds",
		Status:        orders.StatusPendingPayment,
		PaymentStatus: "unpaid",
		Currency:      "PEN",
		GrandTotal:    3000,
		Customer:      orders.Customer{Email: "buyer@example.com", FirstName: "Ana", LastName: "Perez", Phone: "999999999"},
		Shipping:      orders.Shipping{AddressLine: "Av. Siempre Viva 123", DistrictName: "Miraflores"},
		Items:         []orders.Item{{SKU: "SKU-1", Quantity: 1, UnitPrice: 3000}},
	}
	repo := &fakeRepo{order: order}
	store := &fakeStore{}
	pay := &fakePayments{}
	pay.onCharge = func(req payments.ChargeRequest) (payments.Charge, error) {
		if pay.calls == 1 {
			if req.DeviceID != "device-1" {
				t.Fatalf("expected device id on first charge, got %q", req.DeviceID)
			}
			return payments.Charge{}, payments.Err3DSRequired
		}
		if req.Authentication3DS == nil || req.Authentication3DS.XID != "xid-1" {
			t.Fatalf("expected 3DS parameters on retry, got %+v", req.Authentication3DS)
		}
		return payments.Charge{ID: "chr_3ds"}, nil
	}
	service := newService(store, &fakeCatalog{}, repo, pay)

	first, err := service.Confirm(context.Background(), ConfirmInput{
		OrderToken: "token-3ds",
		SourceID:   "tkn_3ds",
		DeviceID:   "device-1",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !first.Requires3DS {
		t.Fatal("expected requires3ds response")
	}
	if repo.order.Status != orders.StatusReserved {
		t.Fatalf("expected reserved order, got %s", repo.order.Status)
	}
	if store.cancelled {
		t.Fatal("3DS challenge must not cancel the reservation")
	}
	if store.created != 1 {
		t.Fatalf("expected one remote order, got %d", store.created)
	}

	second, err := service.Confirm(context.Background(), ConfirmInput{
		OrderToken: "token-3ds",
		SourceID:   "tkn_3ds",
		DeviceID:   "device-1",
		Authentication3DS: &payments.Authentication3DS{
			ECI:  "05",
			XID:  "xid-1",
			CAVV: "cavv-1",
		},
	})
	if err != nil {
		t.Fatalf("unexpected retry error: %v", err)
	}
	if second.Status != orders.StatusSynced {
		t.Fatalf("expected synced after 3DS, got %s", second.Status)
	}
	if store.created != 1 {
		t.Fatalf("3DS retry must not create another remote order, got %d", store.created)
	}
	if store.cancelled {
		t.Fatal("successful 3DS retry must not cancel the order")
	}
}

func TestCancel_ReleasesReservedOrder(t *testing.T) {
	order := orders.Order{
		ID:               "order-cancel",
		PublicToken:      "token-cancel",
		Status:           orders.StatusReserved,
		PaymentStatus:    "unpaid",
		MainStoreOrderID: "123",
	}
	repo := &fakeRepo{order: order}
	store := &fakeStore{}
	service := newService(store, &fakeCatalog{}, repo, &fakePayments{})

	if err := service.Cancel(context.Background(), "token-cancel"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !store.cancelled {
		t.Fatal("expected main store cancellation")
	}
	if repo.order.Status != orders.StatusCancelled || repo.order.PaymentStatus != "cancelled" {
		t.Fatalf("unexpected cancelled order: %+v", repo.order)
	}
}

func TestConfirm_DryRunDoesNotTouchMainStore(t *testing.T) {
	order := orders.Order{
		ID:            "order-dry",
		PublicToken:   "token-dry",
		Status:        orders.StatusPendingPayment,
		PaymentStatus: "unpaid",
		Currency:      "PEN",
		GrandTotal:    3000,
		Customer:      orders.Customer{Email: "buyer@example.com"},
		Items:         []orders.Item{{SKU: "SKU-1", Quantity: 1, UnitPrice: 3000}},
	}
	repo := &fakeRepo{order: order}
	store := &fakeStore{}
	pay := &fakePayments{charge: payments.Charge{ID: "chr_dry"}}
	service := newDryRunService(store, &fakeCatalog{}, repo, pay)

	confirmation, err := service.Confirm(context.Background(), ConfirmInput{OrderToken: "token-dry", SourceID: "tkn_test"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if confirmation.Status != orders.StatusSynced {
		t.Fatalf("expected synced status, got %s", confirmation.Status)
	}
	if store.created != 0 || store.confirmed != 0 || store.cancelled {
		t.Fatalf("dry run must not touch the main store: %+v", store)
	}
	if repo.order.CulqiChargeID != "dry_run_order-dry" {
		t.Fatalf("unexpected charge id: %s", repo.order.CulqiChargeID)
	}
}

func TestConfirm_WhenChargeFails_CancelsReservation(t *testing.T) {
	order := orders.Order{
		ID:            "order-2",
		PublicToken:   "token-2",
		Status:        orders.StatusPendingPayment,
		PaymentStatus: "unpaid",
		Currency:      "PEN",
		GrandTotal:    3000,
		Customer:      orders.Customer{Email: "buyer@example.com"},
		Items:         []orders.Item{{SKU: "SKU-1", Quantity: 1, UnitPrice: 3000}},
	}
	repo := &fakeRepo{order: order}
	store := &fakeStore{}
	pay := &fakePayments{err: errors.New("declined")}
	service := newService(store, &fakeCatalog{}, repo, pay)

	_, err := service.Confirm(context.Background(), ConfirmInput{OrderToken: "token-2", SourceID: "src-1"})
	if !errors.Is(err, ErrPaymentFailed) {
		t.Fatalf("expected ErrPaymentFailed, got %v", err)
	}
	if !store.cancelled {
		t.Fatal("expected cancellation compensation")
	}
	if repo.order.Status != orders.StatusPaymentFailed {
		t.Fatalf("expected payment_failed, got %s", repo.order.Status)
	}
}

func TestParseCents(t *testing.T) {
	tests := map[string]int64{
		"0":      0,
		"10.00":  1000,
		"150.5":  15050,
		"12.999": 1299,
	}
	for input, expected := range tests {
		got, err := parseCents(input)
		if err != nil {
			t.Fatalf("parseCents(%q) error: %v", input, err)
		}
		if got != expected {
			t.Fatalf("parseCents(%q) = %d, want %d", input, got, expected)
		}
	}
}

type fakeQueue struct {
	messages []PaymentConfirmationMessage
	err      error
}

func (f *fakeQueue) EnqueuePaymentConfirmation(_ context.Context, message PaymentConfirmationMessage) error {
	if f.err != nil {
		return f.err
	}
	f.messages = append(f.messages, message)
	return nil
}

func TestConfirm_WithQueue_EnqueuesPaymentConfirmation(t *testing.T) {
	order := orders.Order{
		ID:            "order-queued",
		PublicToken:   "token-queued",
		Status:        orders.StatusPendingPayment,
		PaymentStatus: "unpaid",
		Currency:      "PEN",
		GrandTotal:    3000,
		Customer:      orders.Customer{Email: "buyer@example.com"},
		Items:         []orders.Item{{SKU: "SKU-1", Quantity: 1, UnitPrice: 3000}},
	}
	repo := &fakeRepo{order: order}
	store := &fakeStore{}
	pay := &fakePayments{charge: payments.Charge{ID: "chr_queue"}}
	queue := &fakeQueue{}
	service := newService(store, &fakeCatalog{}, repo, pay)
	service.SetQueue(queue)

	confirmation, err := service.Confirm(context.Background(), ConfirmInput{OrderToken: "token-queued", SourceID: "tkn_test"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if confirmation.Status != orders.StatusPaid {
		t.Fatalf("expected paid status while queued, got %s", confirmation.Status)
	}
	if store.confirmed != 0 {
		t.Fatal("synchronous confirmation should not run when queue succeeds")
	}
	if len(queue.messages) != 1 || queue.messages[0].ChargeID != "chr_queue" {
		t.Fatalf("unexpected queue messages: %+v", queue.messages)
	}
	if repo.order.Status != orders.StatusPaid {
		t.Fatalf("expected paid order, got %s", repo.order.Status)
	}
}

func TestConfirm_WhenQueueFails_FallsBackToSynchronousConfirmation(t *testing.T) {
	order := orders.Order{
		ID:            "order-fallback",
		PublicToken:   "token-fallback",
		Status:        orders.StatusPendingPayment,
		PaymentStatus: "unpaid",
		Currency:      "PEN",
		GrandTotal:    3000,
		Customer:      orders.Customer{Email: "buyer@example.com"},
		Items:         []orders.Item{{SKU: "SKU-1", Quantity: 1, UnitPrice: 3000}},
	}
	repo := &fakeRepo{order: order}
	store := &fakeStore{}
	pay := &fakePayments{charge: payments.Charge{ID: "chr_fallback"}}
	queue := &fakeQueue{err: errors.New("sqs unavailable")}
	service := newService(store, &fakeCatalog{}, repo, pay)
	service.SetQueue(queue)

	confirmation, err := service.Confirm(context.Background(), ConfirmInput{OrderToken: "token-fallback", SourceID: "tkn_test"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if confirmation.Status != orders.StatusSynced {
		t.Fatalf("expected synced fallback, got %s", confirmation.Status)
	}
	if store.confirmed != 1 {
		t.Fatalf("expected synchronous confirmation, got %d calls", store.confirmed)
	}
}

func TestRetrySync_SucceedsForSyncFailedOrder(t *testing.T) {
	store := &fakeStore{}
	repo := &fakeRepo{order: orders.Order{
		ID:            "01ABCDEF",
		Status:        orders.StatusSyncFailed,
		PaymentStatus: "paid",
		CulqiChargeID: "chr_123",
	}}
	service := newService(store, &fakeCatalog{}, repo, &fakePayments{})

	if err := service.RetrySync(context.Background(), repo.order.ID); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if store.confirmed != 1 {
		t.Fatalf("expected one confirmation, got %d", store.confirmed)
	}
	if repo.order.Status != orders.StatusSynced {
		t.Fatalf("expected synced, got %s", repo.order.Status)
	}
}

func TestRetrySync_RejectsOrderWithoutCharge(t *testing.T) {
	store := &fakeStore{}
	repo := &fakeRepo{order: orders.Order{
		ID:     "01ABCDEF",
		Status: orders.StatusSyncFailed,
	}}
	service := newService(store, &fakeCatalog{}, repo, &fakePayments{})

	if err := service.RetrySync(context.Background(), repo.order.ID); err == nil {
		t.Fatal("expected an error for an order without a charge id")
	}
	if store.confirmed != 0 {
		t.Fatalf("expected no confirmation, got %d", store.confirmed)
	}
}

func TestRetrySync_RejectsInvalidStatus(t *testing.T) {
	store := &fakeStore{}
	repo := &fakeRepo{order: orders.Order{
		ID:            "01ABCDEF",
		Status:        orders.StatusPendingPayment,
		CulqiChargeID: "chr_123",
	}}
	service := newService(store, &fakeCatalog{}, repo, &fakePayments{})

	err := service.RetrySync(context.Background(), repo.order.ID)
	if !errors.Is(err, ErrInvalidStatus) {
		t.Fatalf("expected ErrInvalidStatus, got %v", err)
	}
}

func TestMainStoreShippingType(t *testing.T) {
	tests := []struct {
		method string
		want   string
	}{
		{method: "delivery", want: "scheduled"},
		{method: "scheduled", want: "scheduled"},
		{method: "express", want: "express"},
		{method: " EXPRESS ", want: "express"},
		{method: "", want: "scheduled"},
	}

	for _, tc := range tests {
		if got := mainStoreShippingType(tc.method); got != tc.want {
			t.Fatalf("mainStoreShippingType(%q) = %q, want %q", tc.method, got, tc.want)
		}
	}
}
