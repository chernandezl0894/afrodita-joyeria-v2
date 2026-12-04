package orders

import (
	"errors"
	"time"
)

type Status string

const (
	StatusPendingPayment Status = "pending_payment"
	StatusReserved       Status = "reserved"
	StatusPaid           Status = "paid"
	StatusSynced         Status = "synced"
	StatusPaymentFailed  Status = "payment_failed"
	StatusSyncFailed     Status = "sync_failed"
	StatusCancelled      Status = "cancelled"
	StatusRefunded       Status = "refunded"
)

var ErrNotFound = errors.New("orders: not found")

type Item struct {
	VariantID int64  `json:"variantId"`
	SKU       string `json:"sku"`
	Name      string `json:"name"`
	Image     string `json:"image,omitempty"`
	Quantity  int    `json:"quantity"`
	UnitPrice int64  `json:"unitPrice"`
	LineTotal int64  `json:"lineTotal"`
}

type Customer struct {
	Email       string `json:"email"`
	FirstName   string `json:"firstName,omitempty"`
	LastName    string `json:"lastName,omitempty"`
	Phone       string `json:"phone,omitempty"`
	DocType     string `json:"docType,omitempty"`
	DocNumber   string `json:"docNumber,omitempty"`
	Observation string `json:"observation,omitempty"`
}

type Shipping struct {
	CountryID      int64  `json:"countryId"`
	DepartmentID   int64  `json:"departmentId"`
	ProvinceID     int64  `json:"provinceId"`
	DistrictID     int64  `json:"districtId"`
	DepartmentName string `json:"departmentName,omitempty"`
	ProvinceName   string `json:"provinceName,omitempty"`
	DistrictName   string `json:"districtName,omitempty"`
	AddressLine    string `json:"addressLine"`
	Reference      string `json:"reference,omitempty"`
	Method         string `json:"method,omitempty"`
	Cost           int64  `json:"cost"`
}

type Order struct {
	ID               string     `json:"id"`
	PublicToken      string     `json:"publicToken"`
	Status           Status     `json:"status"`
	PaymentStatus    string     `json:"paymentStatus"`
	Currency         string     `json:"currency"`
	Subtotal         int64      `json:"subtotal"`
	ShippingTotal    int64      `json:"shippingTotal"`
	DiscountTotal    int64      `json:"discountTotal"`
	GrandTotal       int64      `json:"grandTotal"`
	Customer         Customer   `json:"customer"`
	Shipping         Shipping   `json:"shipping"`
	Items            []Item     `json:"items"`
	MainStoreOrderID string     `json:"mainStoreOrderId,omitempty"`
	CulqiChargeID    string     `json:"culqiChargeId,omitempty"`
	RefundID         string     `json:"refundId,omitempty"`
	RefundedAt       *time.Time `json:"refundedAt,omitempty"`
	CreatedAt        time.Time  `json:"createdAt"`
	UpdatedAt        time.Time  `json:"updatedAt"`
}
