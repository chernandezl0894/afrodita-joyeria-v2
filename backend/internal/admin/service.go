package admin

import "context"

const (
	defaultLimit int32 = 50
	maxLimit     int32 = 100
)

// Repository is the read-only data source for the admin panel.
type Repository interface {
	Dashboard(ctx context.Context) (Dashboard, error)
	ListInventory(ctx context.Context, limit int32, cursor string) ([]InventoryRow, string, error)
	ListOrders(ctx context.Context, limit int32, cursor, status string) ([]OrderRow, string, error)
	SyncReport(ctx context.Context) (SyncReport, error)
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Dashboard(ctx context.Context) (Dashboard, error) {
	return s.repo.Dashboard(ctx)
}

func (s *Service) Inventory(ctx context.Context, limit int32, cursor string) ([]InventoryRow, string, error) {
	return s.repo.ListInventory(ctx, normalizeLimit(limit), cursor)
}

func (s *Service) Orders(ctx context.Context, limit int32, cursor, status string) ([]OrderRow, string, error) {
	return s.repo.ListOrders(ctx, normalizeLimit(limit), cursor, status)
}

func (s *Service) Sync(ctx context.Context) (SyncReport, error) {
	return s.repo.SyncReport(ctx)
}

func normalizeLimit(limit int32) int32 {
	if limit <= 0 {
		return defaultLimit
	}
	if limit > maxLimit {
		return maxLimit
	}
	return limit
}
