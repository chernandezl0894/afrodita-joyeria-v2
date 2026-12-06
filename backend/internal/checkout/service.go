package checkout

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/catalog"
	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/mainstore"
	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/orders"
	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/payments"
)

var (
	ErrNoItems           = errors.New("checkout: no items")
	ErrStockInsufficient = errors.New("checkout: stock insufficient")
	ErrPaymentFailed     = errors.New("checkout: payment failed")
	ErrInvalidStatus     = errors.New("checkout: invalid status")
	ErrInvalidProvince   = errors.New("checkout: invalid province")
	ErrInvalidInput      = errors.New("checkout: invalid input")
)

// StockError describes an item without enough stock.
type StockError struct {
	SKU       string
	Available int
	Requested int
	Detail    string
}

func (e *StockError) Error() string {
	if e.Detail != "" {
		return e.Detail
	}
	return fmt.Sprintf("insufficient stock for %s: available %d, requested %d", e.SKU, e.Available, e.Requested)
}

func (e *StockError) Unwrap() error { return ErrStockInsufficient }

type Store interface {
	GetInventoryBatch(ctx context.Context, variantIDs []int64) ([]mainstore.InventoryBatch, error)
	GetProvince(ctx context.Context, provinceID int64) (mainstore.Province, error)
	CreateOrder(ctx context.Context, payload mainstore.CreateOrderRequest) (mainstore.RemoteOrder, error)
	ConfirmPayment(ctx context.Context, externalOrderID string, payload mainstore.PaymentRequest) (mainstore.RemoteOrder, error)
	CancelOrder(ctx context.Context, externalOrderID string, payload mainstore.CancelOrderRequest) (mainstore.RemoteOrder, error)
}

type Catalog interface {
	GetVariant(ctx context.Context, id int64) (catalog.Variant, catalog.Product, error)
}

type Payments interface {
	Charge(ctx context.Context, req payments.ChargeRequest) (payments.Charge, error)
}

type Service struct {
	store    Store
	catalog  Catalog
	repo     orders.Repository
	payments Payments
	queue    Queue
	logger   *slog.Logger
	now      func() time.Time
	dryRun   bool
}

func NewService(
	store Store,
	catalogRepo Catalog,
	repo orders.Repository,
	paymentsClient Payments,
	dryRun bool,
	logger *slog.Logger,
) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{
		store:    store,
		catalog:  catalogRepo,
		repo:     repo,
		payments: paymentsClient,
		logger:   logger,
		now:      func() time.Time { return time.Now().UTC() },
		dryRun:   dryRun,
	}
}

// SetQueue enables asynchronous payment confirmation after a successful charge.
func (s *Service) SetQueue(queue Queue) {
	s.queue = queue
}

type ItemInput struct {
	VariantID int64 `json:"variantId"`
	Quantity  int   `json:"quantity"`
}

type PrepareInput struct {
	Items    []ItemInput     `json:"items"`
	Customer orders.Customer `json:"customer"`
	Shipping orders.Shipping `json:"shipping"`
}

type Preparation struct {
	OrderToken string `json:"orderToken"`
	OrderID    string `json:"orderId"`
	Amount     int64  `json:"amount"`
	Currency   string `json:"currency"`
}

type ConfirmInput struct {
	OrderToken        string                      `json:"orderToken"`
	SourceID          string                      `json:"sourceId"`
	DeviceID          string                      `json:"deviceId"`
	Authentication3DS *payments.Authentication3DS `json:"authentication3DS,omitempty"`
}

type Confirmation struct {
	OrderToken    string        `json:"orderToken"`
	Status        orders.Status `json:"status"`
	PaymentStatus string        `json:"paymentStatus"`
	CulqiChargeID string        `json:"culqiChargeId,omitempty"`
	Requires3DS   bool          `json:"requires3ds,omitempty"`
}

// Prepare validates stock and prices and creates a pending local order.
func (s *Service) Prepare(ctx context.Context, input PrepareInput) (Preparation, error) {
	if len(input.Items) == 0 {
		return Preparation{}, ErrNoItems
	}

	email := strings.TrimSpace(input.Customer.Email)
	if email == "" {
		return Preparation{}, fmt.Errorf("%w: customer email is required", ErrInvalidInput)
	}
	if input.Shipping.ProvinceID == 0 {
		return Preparation{}, ErrInvalidProvince
	}

	variantIDs := make([]int64, 0, len(input.Items))
	for _, item := range input.Items {
		if item.VariantID == 0 || item.Quantity < 1 {
			return Preparation{}, fmt.Errorf("%w: invalid item", ErrInvalidInput)
		}
		variantIDs = append(variantIDs, item.VariantID)
	}

	batch, err := s.store.GetInventoryBatch(ctx, variantIDs)
	if err != nil {
		return Preparation{}, err
	}

	batchByID := make(map[int64]mainstore.InventoryBatch, len(batch))
	for _, item := range batch {
		batchByID[item.VariantID] = item
	}

	province, err := s.store.GetProvince(ctx, input.Shipping.ProvinceID)
	if err != nil || !province.IsActive {
		return Preparation{}, ErrInvalidProvince
	}

	shippingCost, err := parseCents(province.ShippingPrice)
	if err != nil {
		return Preparation{}, fmt.Errorf("%w: invalid shipping price", ErrInvalidProvince)
	}

	items := make([]orders.Item, 0, len(input.Items))
	var subtotal int64

	for _, requested := range input.Items {
		current, ok := batchByID[requested.VariantID]
		if !ok || current.StockAvailable < requested.Quantity {
			available := 0
			sku := ""
			if ok {
				available = current.StockAvailable
				sku = current.SKU
			}
			return Preparation{}, &StockError{
				SKU:       sku,
				Available: available,
				Requested: requested.Quantity,
			}
		}

		variant, product, err := s.catalog.GetVariant(ctx, requested.VariantID)
		if err != nil {
			return Preparation{}, &StockError{
				SKU:       current.SKU,
				Available: 0,
				Requested: requested.Quantity,
			}
		}

		image := variant.Image
		if image == "" {
			image = product.Image
		}

		lineTotal := current.Price * int64(requested.Quantity)
		items = append(items, orders.Item{
			VariantID: requested.VariantID,
			SKU:       current.SKU,
			Name:      product.Name,
			Image:     image,
			Quantity:  requested.Quantity,
			UnitPrice: current.Price,
			LineTotal: lineTotal,
		})
		subtotal += lineTotal
	}

	shipping := input.Shipping
	shipping.Cost = shippingCost

	now := s.now()
	order := orders.Order{
		ID:            ulid.Make().String(),
		PublicToken:   randomToken(),
		Status:        orders.StatusPendingPayment,
		PaymentStatus: "unpaid",
		Currency:      "PEN",
		Subtotal:      subtotal,
		ShippingTotal: shippingCost,
		DiscountTotal: 0,
		GrandTotal:    subtotal + shippingCost,
		Customer:      input.Customer,
		Shipping:      shipping,
		Items:         items,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := s.repo.Create(ctx, order); err != nil {
		s.logger.Error("checkout.order_create_failed", "order_id", order.ID, "error", err)
		return Preparation{}, err
	}

	return Preparation{
		OrderToken: order.PublicToken,
		OrderID:    order.ID,
		Amount:     order.GrandTotal,
		Currency:   order.Currency,
	}, nil
}

// GetOrder returns an order by its public token.
func (s *Service) GetOrder(ctx context.Context, token string) (orders.Order, error) {
	return s.repo.GetByToken(ctx, token)
}

// Cancel releases a reservation when 3DS authentication is abandoned or fails.
func (s *Service) Cancel(ctx context.Context, orderToken string) error {
	order, err := s.repo.GetByToken(ctx, orderToken)
	if err != nil {
		return err
	}

	switch order.Status {
	case orders.StatusReserved:
		if _, err := s.store.CancelOrder(ctx, order.ID, mainstore.CancelOrderRequest{
			Note: "3DS authentication failed or abandoned",
		}); err != nil {
			return err
		}
	case orders.StatusPendingPayment:
		// No stock was reserved in the main store yet.
	default:
		return ErrInvalidStatus
	}

	order.Status = orders.StatusCancelled
	order.PaymentStatus = "cancelled"
	order.UpdatedAt = s.now()
	return s.repo.Update(ctx, order)
}

// RetrySync re-confirms a paid order that never reached the main store.
// It is used by the admin panel for orders whose status is sync_failed.
func (s *Service) RetrySync(ctx context.Context, orderID string) error {
	order, err := s.repo.GetByID(ctx, orderID)
	if err != nil {
		return err
	}

	if order.Status != orders.StatusSyncFailed && order.Status != orders.StatusPaid {
		return ErrInvalidStatus
	}
	if order.CulqiChargeID == "" {
		return fmt.Errorf("checkout: order %s has no Culqi charge id", order.ID)
	}

	if _, err := s.store.ConfirmPayment(ctx, order.ID, mainstore.PaymentRequest{
		PaymentStatus:    "paid",
		PaymentReference: order.CulqiChargeID,
		PaidAt:           order.UpdatedAt.UTC().Format(time.RFC3339),
	}); err != nil {
		return err
	}

	order.Status = orders.StatusSynced
	order.PaymentStatus = "paid"
	order.UpdatedAt = s.now()
	if err := s.repo.Update(ctx, order); err != nil {
		return err
	}

	s.logger.Info("checkout.manual_sync_retry", "order_id", order.ID)
	return nil
}

// Confirm reserves stock, charges with Culqi and confirms the payment.
func (s *Service) Confirm(ctx context.Context, input ConfirmInput) (Confirmation, error) {
	order, err := s.repo.GetByToken(ctx, input.OrderToken)
	if err != nil {
		return Confirmation{}, err
	}

	skipRemoteOrder := false
	switch order.Status {
	case orders.StatusPaid, orders.StatusSynced, orders.StatusSyncFailed:
		return confirmation(order), nil
	case orders.StatusPendingPayment:
		// continue
	case orders.StatusReserved:
		// The stock was already reserved and Culqi asked for 3DS. Retry the
		// charge with the authentication parameters instead of duplicating
		// the order in the main store.
		skipRemoteOrder = true
	default:
		return Confirmation{}, ErrInvalidStatus
	}

	if strings.TrimSpace(input.SourceID) == "" {
		return Confirmation{}, fmt.Errorf("%w: payment source is required", ErrInvalidInput)
	}

	// Dry run keeps development safe: the UI flow runs end to end without
	// reserving stock or marking a real order as paid in the main store.
	if s.dryRun {
		order.Status = orders.StatusSynced
		order.PaymentStatus = "paid"
		order.CulqiChargeID = "dry_run_" + order.ID
		order.UpdatedAt = s.now()
		if err := s.repo.Update(ctx, order); err != nil {
			return Confirmation{}, err
		}
		s.logger.Info("checkout.dry_run.confirmed", "order_id", order.ID)
		return confirmation(order), nil
	}

	if !skipRemoteOrder {
		remote, err := s.store.CreateOrder(ctx, mainstore.CreateOrderRequest{
			ExternalOrderID: order.ID,
			Currency:        order.Currency,
			ShippingCost:    order.ShippingTotal,
			DiscountAmount:  order.DiscountTotal,
			OrderStatus:     "pending",
			PaymentStatus:   "unpaid",
			Customer: mainstore.OrderCustomer{
				Email:       order.Customer.Email,
				Contact:     customerName(order),
				FirstName:   order.Customer.FirstName,
				LastName:    order.Customer.LastName,
				Phone:       order.Customer.Phone,
				DocType:     order.Customer.DocType,
				DocNumber:   order.Customer.DocNumber,
				Observation: shippingObservation(order),
			},
			Shipping: &mainstore.OrderShippingRequest{
				Department: order.Shipping.DepartmentName,
				Province:   order.Shipping.ProvinceName,
				District:   order.Shipping.DistrictName,
				Address:    order.Shipping.AddressLine,
				Reference:  order.Shipping.Reference,
				Type:       mainStoreShippingType(order.Shipping.Method),
			},
			Items: orderItemRequests(order),
		})
		if err != nil {
			s.logger.Error("checkout.remote_order.failed", "order_id", order.ID, "error", err)
			var apiErr *mainstore.APIError
			if errors.As(err, &apiErr) && apiErr.Status == 422 {
				return Confirmation{}, &StockError{Detail: apiErr.Message}
			}
			return Confirmation{}, err
		}

		order.Status = orders.StatusReserved
		order.MainStoreOrderID = strconv.FormatInt(remote.ID, 10)
		order.UpdatedAt = s.now()
		if err := s.repo.Update(ctx, order); err != nil {
			return Confirmation{}, err
		}
	}

	charge, err := s.payments.Charge(ctx, payments.ChargeRequest{
		Amount:            order.GrandTotal,
		Currency:          order.Currency,
		Email:             order.Customer.Email,
		SourceID:          input.SourceID,
		Description:       "Afrodita Joyería " + order.ID,
		Metadata:          map[string]string{"orderId": order.ID},
		DeviceID:          input.DeviceID,
		FirstName:         order.Customer.FirstName,
		LastName:          order.Customer.LastName,
		Phone:             order.Customer.Phone,
		Address:           order.Shipping.AddressLine,
		City:              shippingCity(order),
		CountryCode:       "PE",
		Authentication3DS: input.Authentication3DS,
	})
	if errors.Is(err, payments.Err3DSRequired) {
		order.Status = orders.StatusReserved
		order.UpdatedAt = s.now()
		if err := s.repo.Update(ctx, order); err != nil {
			return Confirmation{}, err
		}
		s.logger.Info("checkout.payment.3ds_required", "order_id", order.ID)
		return Confirmation{
			OrderToken:    order.PublicToken,
			Status:        order.Status,
			PaymentStatus: order.PaymentStatus,
			Requires3DS:   true,
		}, nil
	}
	if err != nil {
		_, _ = s.store.CancelOrder(ctx, order.ID, mainstore.CancelOrderRequest{
			Note: "Payment failed",
		})
		order.Status = orders.StatusPaymentFailed
		order.PaymentStatus = "failed"
		order.UpdatedAt = s.now()
		_ = s.repo.Update(ctx, order)

		s.logger.Error("checkout.payment.failed", "order_id", order.ID, "error", err)
		return Confirmation{}, ErrPaymentFailed
	}

	order.Status = orders.StatusPaid
	order.PaymentStatus = "paid"
	order.CulqiChargeID = charge.ID
	order.UpdatedAt = s.now()
	if err := s.repo.Update(ctx, order); err != nil {
		return Confirmation{}, err
	}

	if s.queue != nil {
		message := PaymentConfirmationMessage{
			OrderID:    order.ID,
			OrderToken: order.PublicToken,
			ChargeID:   charge.ID,
			PaidAt:     s.now().Format(time.RFC3339),
		}
		if err := s.queue.EnqueuePaymentConfirmation(ctx, message); err == nil {
			s.logger.Info("checkout.payment.enqueued", "order_id", order.ID)
			return confirmation(order), nil
		} else {
			s.logger.Error("checkout.payment.enqueue_failed", "order_id", order.ID, "error", err)
		}
	}

	if _, err := s.store.ConfirmPayment(ctx, order.ID, mainstore.PaymentRequest{
		PaymentStatus:    "paid",
		PaymentReference: charge.ID,
		PaidAt:           s.now().Format(time.RFC3339),
	}); err != nil {
		order.Status = orders.StatusSyncFailed
		order.UpdatedAt = s.now()
		_ = s.repo.Update(ctx, order)

		s.logger.Error("checkout.payment.sync_failed", "order_id", order.ID, "error", err)
		return confirmation(order), nil
	}

	order.Status = orders.StatusSynced
	order.UpdatedAt = s.now()
	_ = s.repo.Update(ctx, order)

	return confirmation(order), nil
}

// shippingObservation builds a readable address for the main store order,
// which only accepts free-form customer observations.
func customerName(order orders.Order) string {
	name := strings.TrimSpace(order.Customer.FirstName + " " + order.Customer.LastName)
	if name == "" {
		return strings.TrimSpace(order.Customer.Email)
	}
	return name
}

// mainStoreShippingType maps the storefront method to the main store enum.
// The storefront only offers a scheduled home delivery today, which it sends
// as "delivery"; the main store stores express or scheduled.
func mainStoreShippingType(method string) string {
	if strings.EqualFold(strings.TrimSpace(method), "express") {
		return "express"
	}
	return "scheduled"
}

func shippingCity(order orders.Order) string {
	if value := strings.TrimSpace(order.Shipping.DistrictName); value != "" {
		return value
	}
	return strings.TrimSpace(order.Shipping.ProvinceName)
}

func shippingObservation(order orders.Order) string {
	parts := make([]string, 0, 4)
	location := make([]string, 0, 3)
	for _, name := range []string{
		order.Shipping.DistrictName,
		order.Shipping.ProvinceName,
		order.Shipping.DepartmentName,
	} {
		if name = strings.TrimSpace(name); name != "" {
			location = append(location, name)
		}
	}
	if len(location) > 0 {
		parts = append(parts, strings.Join(location, ", "))
	}
	if address := strings.TrimSpace(order.Shipping.AddressLine); address != "" {
		parts = append(parts, address)
	}
	if reference := strings.TrimSpace(order.Shipping.Reference); reference != "" {
		parts = append(parts, "Ref: "+reference)
	}

	summary := strings.Join(parts, " · ")
	observation := strings.TrimSpace(order.Customer.Observation)
	switch {
	case summary != "" && observation != "":
		observation = "Envío: " + summary + ". " + observation
	case summary != "":
		observation = "Envío: " + summary
	}

	return truncateRunes(observation, 300)
}

func truncateRunes(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit])
}

func confirmation(order orders.Order) Confirmation {
	return Confirmation{
		OrderToken:    order.PublicToken,
		Status:        order.Status,
		PaymentStatus: order.PaymentStatus,
		CulqiChargeID: order.CulqiChargeID,
	}
}

func orderItemRequests(order orders.Order) []mainstore.OrderItemRequest {
	items := make([]mainstore.OrderItemRequest, 0, len(order.Items))
	for _, item := range order.Items {
		items = append(items, mainstore.OrderItemRequest{
			SKU:          item.SKU,
			Quantity:     item.Quantity,
			PricePerUnit: item.UnitPrice,
		})
	}
	return items
}

func parseCents(value string) (int64, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, nil
	}

	parts := strings.SplitN(value, ".", 2)
	soles, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return 0, err
	}

	var cents int64
	if len(parts) == 2 {
		fraction := parts[1]
		if len(fraction) > 2 {
			fraction = fraction[:2]
		}
		for len(fraction) < 2 {
			fraction += "0"
		}
		cents, err = strconv.ParseInt(fraction, 10, 64)
		if err != nil {
			return 0, err
		}
	}

	return soles*100 + cents, nil
}

func randomToken() string {
	buffer := make([]byte, 32)
	_, _ = rand.Read(buffer)
	return hex.EncodeToString(buffer)
}
