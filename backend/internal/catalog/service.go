package catalog

import "context"

const (
	defaultLimit int32 = 24
	maxLimit     int32 = 100
)

// Service exposes read operations over the catalog.
type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetBySlug(ctx context.Context, slug string) (Product, error) {
	return s.repo.GetProductBySlug(ctx, slug)
}

func (s *Service) GetVariant(ctx context.Context, id int64) (Variant, Product, error) {
	return s.repo.GetVariant(ctx, id)
}

func (s *Service) List(ctx context.Context, listing Listing, limit int32, cursor string) ([]Product, string, error) {
	if limit <= 0 {
		limit = defaultLimit
	}
	if limit > maxLimit {
		limit = maxLimit
	}
	return s.repo.ListProducts(ctx, listing, limit, cursor)
}

func (s *Service) Brands(ctx context.Context) ([]Brand, error) {
	return s.repo.ListBrands(ctx)
}

func (s *Service) SitemapProducts(ctx context.Context) ([]SitemapProduct, error) {
	return s.repo.ListProductSitemap(ctx)
}

func (s *Service) Categories(ctx context.Context) ([]Category, error) {
	return s.repo.ListCategories(ctx)
}

func (s *Service) Subcategories(ctx context.Context, categoryID int64) ([]Subcategory, error) {
	return s.repo.ListSubcategories(ctx, categoryID)
}
