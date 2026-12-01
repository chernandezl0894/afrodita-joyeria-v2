package catalog

import (
	"context"
	"errors"
)

var ErrNotFound = errors.New("catalog: not found")

// ListingKind selects the partition used to list product pointers.
type ListingKind string

const (
	ListingPublished   ListingKind = "published"
	ListingCategory    ListingKind = "category"
	ListingSubcategory ListingKind = "subcategory"
	ListingBrand       ListingKind = "brand"
)

// Listing identifies a product listing partition.
type Listing struct {
	Kind ListingKind
	ID   string
}

// Repository is the read side of the catalog.
type Repository interface {
	GetProduct(ctx context.Context, id int64) (Product, error)
	GetProductBySlug(ctx context.Context, slug string) (Product, error)
	GetVariant(ctx context.Context, id int64) (Variant, Product, error)
	ListProducts(ctx context.Context, listing Listing, limit int32, cursor string) ([]Product, string, error)
	ListProductSitemap(ctx context.Context) ([]SitemapProduct, error)
	ListBrands(ctx context.Context) ([]Brand, error)
	ListCategories(ctx context.Context) ([]Category, error)
	ListSubcategories(ctx context.Context, categoryID int64) ([]Subcategory, error)
}
