package catalog

import "time"

type Tag struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type Image struct {
	ID        string            `json:"id"`
	URL       string            `json:"url"`
	Sizes     map[string]string `json:"sizes,omitempty"`
	SortOrder int               `json:"sortOrder"`
	IsPrimary bool              `json:"isPrimary"`
	Alt       string            `json:"alt,omitempty"`
	VariantID *int64            `json:"variantId,omitempty"`
}

type Variant struct {
	ID             int64             `json:"id"`
	ProductID      int64             `json:"productId"`
	SKU            string            `json:"sku"`
	Price          int64             `json:"price"`
	SalePrice      *int64            `json:"salePrice,omitempty"`
	Color          string            `json:"color,omitempty"`
	Hex            string            `json:"hex,omitempty"`
	Size           string            `json:"size,omitempty"`
	Image          string            `json:"image,omitempty"`
	ImageSizes     map[string]string `json:"imageSizes,omitempty"`
	StockOnHand    int               `json:"stockOnHand"`
	StockAvailable int               `json:"stockAvailable"`
	UpdatedAt      time.Time         `json:"updatedAt"`
}

type Product struct {
	ID               int64             `json:"id"`
	Name             string            `json:"name"`
	Slug             string            `json:"slug"`
	Description      string            `json:"description"`
	ShortDescription string            `json:"shortDescription,omitempty"`
	Material         string            `json:"material,omitempty"`
	CareInstructions string            `json:"careInstructions,omitempty"`
	SizeAndFit       string            `json:"sizeAndFit,omitempty"`
	DeliveryInfo     string            `json:"deliveryInfo,omitempty"`
	Status           string            `json:"status"`
	BrandID          int64             `json:"brandId"`
	CategoryID       int64             `json:"categoryId"`
	SubcategoryID    int64             `json:"subcategoryId"`
	Image            string            `json:"image"`
	ImageSizes       map[string]string `json:"imageSizes,omitempty"`
	YoutubeVideoID   string            `json:"youtubeVideoId,omitempty"`
	Tags             []Tag             `json:"tags,omitempty"`
	Variants         []Variant         `json:"variants,omitempty"`
	Images           []Image           `json:"images,omitempty"`
	CreatedAt        time.Time         `json:"createdAt"`
	UpdatedAt        time.Time         `json:"updatedAt"`
}

type Brand struct {
	ID         int64             `json:"id"`
	Name       string            `json:"name"`
	Slug       string            `json:"slug"`
	Image      string            `json:"image,omitempty"`
	ImageSizes map[string]string `json:"imageSizes,omitempty"`
	IsActive   bool              `json:"isActive"`
	UpdatedAt  time.Time         `json:"updatedAt"`
}

type Category struct {
	ID         int64             `json:"id"`
	Name       string            `json:"name"`
	Slug       string            `json:"slug"`
	Image      string            `json:"image,omitempty"`
	ImageSizes map[string]string `json:"imageSizes,omitempty"`
	IsActive   bool              `json:"isActive"`
	UpdatedAt  time.Time         `json:"updatedAt"`
}

type Subcategory struct {
	ID         int64             `json:"id"`
	CategoryID int64             `json:"categoryId"`
	Name       string            `json:"name"`
	Slug       string            `json:"slug"`
	Image      string            `json:"image,omitempty"`
	ImageSizes map[string]string `json:"imageSizes,omitempty"`
	IsActive   bool              `json:"isActive"`
	UpdatedAt  time.Time         `json:"updatedAt"`
}

type SitemapProduct struct {
	Slug      string    `json:"slug"`
	UpdatedAt time.Time `json:"updatedAt"`
}
