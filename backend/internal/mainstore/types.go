package mainstore

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// PageMeta is the pagination envelope returned by the main store sync API.
type PageMeta struct {
	NextCursor *string `json:"next_cursor"`
	HasMore    bool    `json:"has_more"`
	PerPage    int     `json:"per_page"`
	SyncedAt   string  `json:"synced_at"`
}

// SyncedAtUTC parses the response timestamp, falling back to now on invalid input.
func (m PageMeta) SyncedAtUTC() time.Time {
	t, err := time.Parse(time.RFC3339, m.SyncedAt)
	if err != nil {
		return time.Now().UTC()
	}
	return t.UTC()
}

type page[T any] struct {
	Data []T      `json:"data"`
	Meta PageMeta `json:"meta"`
}

// FlexBool accepts the booleans and 0/1 integers returned by the main store.
type FlexBool bool

func (b *FlexBool) UnmarshalJSON(data []byte) error {
	switch strings.TrimSpace(string(data)) {
	case "true", "1":
		*b = true
	case "false", "0", "null":
		*b = false
	default:
		return fmt.Errorf("mainstore: invalid boolean %s", data)
	}
	return nil
}

type ImageSizes map[string]string

// UnmarshalJSON tolerates the empty array returned by some resources when no image exists.
func (s *ImageSizes) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) || trimmed[0] == '[' {
		*s = nil
		return nil
	}

	var decoded map[string]string
	if err := json.Unmarshal(trimmed, &decoded); err != nil {
		return err
	}
	*s = ImageSizes(decoded)
	return nil
}

type Brand struct {
	ID         int64      `json:"id"`
	Name       string     `json:"name"`
	Slug       string     `json:"slug"`
	Image      string     `json:"image"`
	ImageSizes ImageSizes `json:"image_sizes"`
	IsActive   bool       `json:"is_active"`
	UpdatedAt  string     `json:"updated_at"`
	DeletedAt  *string    `json:"deleted_at"`
}

type Category struct {
	ID         int64      `json:"id"`
	Name       string     `json:"name"`
	Slug       string     `json:"slug"`
	Image      string     `json:"image"`
	ImageSizes ImageSizes `json:"image_sizes"`
	IsActive   bool       `json:"is_active"`
	UpdatedAt  string     `json:"updated_at"`
	DeletedAt  *string    `json:"deleted_at"`
}

type Subcategory struct {
	ID         int64      `json:"id"`
	CategoryID int64      `json:"category_id"`
	Name       string     `json:"name"`
	Slug       string     `json:"slug"`
	Image      string     `json:"image"`
	ImageSizes ImageSizes `json:"image_sizes"`
	IsActive   bool       `json:"is_active"`
	UpdatedAt  string     `json:"updated_at"`
	DeletedAt  *string    `json:"deleted_at"`
}

type Tag struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type Product struct {
	ID               int64      `json:"id"`
	Name             string     `json:"name"`
	Slug             string     `json:"slug"`
	Description      string     `json:"description"`
	ShortDescription string     `json:"short_description"`
	Material         string     `json:"material"`
	CareInstructions string     `json:"care_instructions"`
	SizeAndFit       string     `json:"size_and_fit"`
	DeliveryInfo     string     `json:"delivery_info"`
	Image            string     `json:"image"`
	ImageSizes       ImageSizes `json:"image_sizes"`
	Status           string     `json:"status"`
	SubcategoryID    int64      `json:"subcategory_id"`
	BrandID          int64      `json:"brand_id"`
	YoutubeVideoID   *string    `json:"youtube_video_id"`
	CreatedAt        string     `json:"created_at"`
	UpdatedAt        string     `json:"updated_at"`
	DeletedAt        *string    `json:"deleted_at"`
	Tags             []Tag      `json:"tags"`
}

type Variant struct {
	ID                    int64      `json:"id"`
	ProductID             int64      `json:"product_id"`
	SKU                   string     `json:"sku"`
	Code                  *string    `json:"code"`
	Image                 string     `json:"image"`
	ImageSizes            ImageSizes `json:"image_sizes"`
	Price                 int64      `json:"price"`
	SalePrice             *int64     `json:"sale_price"`
	Color                 *string    `json:"color"`
	Hex                   *string    `json:"hex"`
	Size                  *string    `json:"size"`
	IncludeInMerchant     bool       `json:"include_in_merchant"`
	GTIN                  *string    `json:"gtin"`
	MPN                   *string    `json:"mpn"`
	GoogleProductCategory *string    `json:"google_product_category"`
	SalePriceStartsAt     *string    `json:"sale_price_starts_at"`
	SalePriceEndsAt       *string    `json:"sale_price_ends_at"`
	CreatedAt             string     `json:"created_at"`
	UpdatedAt             string     `json:"updated_at"`
	DeletedAt             *string    `json:"deleted_at"`
}

type VariantImage struct {
	ID        string     `json:"id"`
	ProductID int64      `json:"product_id"`
	VariantID *int64     `json:"variant_id"`
	URL       string     `json:"url"`
	Sizes     ImageSizes `json:"sizes"`
	SortOrder int        `json:"sort_order"`
	IsPrimary bool       `json:"is_primary"`
	Alt       *string    `json:"alt"`
	UpdatedAt string     `json:"updated_at"`
	DeletedAt *string    `json:"deleted_at"`
}

type Inventory struct {
	VariantID      int64  `json:"variant_id"`
	StockOnHand    int    `json:"stock_on_hand"`
	StockReserved  int    `json:"stock_reserved"`
	StockAvailable int    `json:"stock_available"`
	UpdatedAt      string `json:"updated_at"`
}

type InventoryBatch struct {
	VariantID      int64  `json:"variant_id"`
	SKU            string `json:"sku"`
	StockOnHand    int    `json:"stock_on_hand"`
	StockReserved  int    `json:"stock_reserved"`
	StockAvailable int    `json:"stock_available"`
	Price          int64  `json:"price"`
	SalePrice      *int64 `json:"sale_price"`
	UpdatedAt      string `json:"updated_at"`
}

type Province struct {
	ID            int64    `json:"id"`
	DepartmentID  int64    `json:"department_id"`
	Name          string   `json:"name"`
	UbigeoCode    string   `json:"ubigeo_code"`
	ShippingPrice string   `json:"shipping_price"`
	IsActive      FlexBool `json:"is_active"`
	UpdatedAt     string   `json:"updated_at"`
}

// AddressCountry is the root of the shipping address tree returned by the main store.
// Review is an approved store or product review from the main store.
type Review struct {
	ID                 int64   `json:"id"`
	Type               string  `json:"type"`
	Source             string  `json:"source"`
	Rating             int     `json:"rating"`
	Comment            string  `json:"comment"`
	ReviewerName       string  `json:"reviewer_name"`
	ReviewerAvatarURL  string  `json:"reviewer_avatar_url"`
	ProductID          int64   `json:"product_id"`
	SubmittedAt        *string `json:"submitted_at"`
	IsVerifiedPurchase bool    `json:"is_verified_purchase"`
	UpdatedAt          *string `json:"updated_at"`
}

type AddressCountry struct {
	ID          int64               `json:"id"`
	Name        string              `json:"name"`
	ISOCode2    string              `json:"iso_code_2"`
	ISOCode3    string              `json:"iso_code_3"`
	IsActive    FlexBool            `json:"is_active"`
	Departments []AddressDepartment `json:"departments"`
	UpdatedAt   string              `json:"updated_at"`
}

type AddressDepartment struct {
	ID         int64             `json:"id"`
	CountryID  int64             `json:"country_id"`
	Name       string            `json:"name"`
	UbigeoCode string            `json:"ubigeo_code"`
	Provinces  []AddressProvince `json:"provinces"`
	UpdatedAt  string            `json:"updated_at"`
}

type AddressProvince struct {
	ID            int64             `json:"id"`
	DepartmentID  int64             `json:"department_id"`
	Name          string            `json:"name"`
	UbigeoCode    string            `json:"ubigeo_code"`
	ShippingPrice string            `json:"shipping_price"`
	IsActive      FlexBool          `json:"is_active"`
	Districts     []AddressDistrict `json:"districts"`
	UpdatedAt     string            `json:"updated_at"`
}

type AddressDistrict struct {
	ID                 int64    `json:"id"`
	ProvinceID         int64    `json:"province_id"`
	Name               string   `json:"name"`
	UbigeoCode         string   `json:"ubigeo_code"`
	ShippingPrice      string   `json:"shipping_price"`
	HasDeliveryExpress FlexBool `json:"has_delivery_express"`
	IsActive           FlexBool `json:"is_active"`
	UpdatedAt          string   `json:"updated_at"`
}

type RemoteOrder struct {
	ID            int64   `json:"id"`
	CustomerID    *int64  `json:"customer_id"`
	Status        string  `json:"status"`
	PaymentStatus string  `json:"payment_status"`
	Currency      string  `json:"currency"`
	Subtotal      int64   `json:"subtotal"`
	DiscountTotal int64   `json:"discount_total"`
	ShippingTotal int64   `json:"shipping_total"`
	TaxTotal      int64   `json:"tax_total"`
	GrandTotal    int64   `json:"grand_total"`
	PlacedAt      *string `json:"placed_at"`
	UpdatedAt     *string `json:"updated_at"`
}

type OrderCustomer struct {
	Email       string `json:"email"`
	Contact     string `json:"contact,omitempty"`
	FirstName   string `json:"first_name,omitempty"`
	LastName    string `json:"last_name,omitempty"`
	Phone       string `json:"phone,omitempty"`
	DocType     string `json:"doc_type,omitempty"`
	DocNumber   string `json:"doc_number,omitempty"`
	Observation string `json:"observation,omitempty"`
}

type OrderItemRequest struct {
	SKU          string `json:"sku"`
	Quantity     int    `json:"quantity"`
	PricePerUnit int64  `json:"price_per_unit"`
}

type OrderShippingRequest struct {
	Department string `json:"department,omitempty"`
	Province   string `json:"province,omitempty"`
	District   string `json:"district,omitempty"`
	Address    string `json:"address,omitempty"`
	Reference  string `json:"reference,omitempty"`
	Type       string `json:"type,omitempty"`
}

type CreateOrderRequest struct {
	ExternalOrderID string                `json:"external_order_id"`
	Currency        string                `json:"currency"`
	ShippingCost    int64                 `json:"shipping_cost"`
	DiscountAmount  int64                 `json:"discount_amount"`
	OrderStatus     string                `json:"order_status"`
	PaymentStatus   string                `json:"payment_status"`
	Customer        OrderCustomer         `json:"customer"`
	Shipping        *OrderShippingRequest `json:"shipping,omitempty"`
	Items           []OrderItemRequest    `json:"items"`
}

type PaymentRequest struct {
	PaymentStatus    string `json:"payment_status"`
	PaymentReference string `json:"payment_reference,omitempty"`
	PaidAt           string `json:"paid_at,omitempty"`
}

type CancelOrderRequest struct {
	Note         string `json:"note,omitempty"`
	MarkRefunded bool   `json:"mark_refunded"`
}
