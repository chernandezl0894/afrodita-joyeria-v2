package mainstore

import (
	"bytes"
	"encoding/json"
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
	ID             int64      `json:"id"`
	Name           string     `json:"name"`
	Slug           string     `json:"slug"`
	Description    string     `json:"description"`
	Image          string     `json:"image"`
	ImageSizes     ImageSizes `json:"image_sizes"`
	Status         string     `json:"status"`
	SubcategoryID  int64      `json:"subcategory_id"`
	BrandID        int64      `json:"brand_id"`
	YoutubeVideoID *string    `json:"youtube_video_id"`
	CreatedAt      string     `json:"created_at"`
	UpdatedAt      string     `json:"updated_at"`
	DeletedAt      *string    `json:"deleted_at"`
	Tags           []Tag      `json:"tags"`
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
