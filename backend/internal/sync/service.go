package sync

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/mainstore"
)

const defaultPerPage = 200

// State is the persisted sync watermark for a resource.
type State struct {
	Resource       string `json:"resource"`
	Cursor         string `json:"cursor,omitempty"`
	Watermark      string `json:"watermark,omitempty"`
	LastRunAt      string `json:"lastRunAt,omitempty"`
	LastSuccessAt  string `json:"lastSuccessAt,omitempty"`
	LastError      string `json:"lastError,omitempty"`
	Status         string `json:"status"`
	ItemsProcessed int    `json:"itemsProcessed"`
}

// Run is a single sync execution record.
type Run struct {
	Resource   string `json:"resource"`
	StartedAt  string `json:"startedAt"`
	FinishedAt string `json:"finishedAt,omitempty"`
	Status     string `json:"status"`
	Pages      int    `json:"pages"`
	Items      int    `json:"items"`
	Error      string `json:"error,omitempty"`
}

// Store is the read API of the main store.
type Store interface {
	FetchBrands(ctx context.Context, updatedSince string, cursor *string, perPage int) ([]mainstore.Brand, mainstore.PageMeta, error)
	FetchCategories(ctx context.Context, updatedSince string, cursor *string, perPage int) ([]mainstore.Category, mainstore.PageMeta, error)
	FetchSubcategories(ctx context.Context, updatedSince string, cursor *string, perPage int) ([]mainstore.Subcategory, mainstore.PageMeta, error)
	FetchProducts(ctx context.Context, updatedSince string, cursor *string, perPage int) ([]mainstore.Product, mainstore.PageMeta, error)
	FetchVariants(ctx context.Context, updatedSince string, cursor *string, perPage int) ([]mainstore.Variant, mainstore.PageMeta, error)
	FetchVariantImages(ctx context.Context, updatedSince string, cursor *string, perPage int) ([]mainstore.VariantImage, mainstore.PageMeta, error)
	FetchInventory(ctx context.Context, updatedSince string, cursor *string, perPage int) ([]mainstore.Inventory, mainstore.PageMeta, error)
}

// Repository persists sync state and the catalog.
type Repository interface {
	stateRepository
	UpsertBrand(ctx context.Context, brand mainstore.Brand) error
	UpsertCategory(ctx context.Context, category mainstore.Category) error
	UpsertSubcategory(ctx context.Context, sub mainstore.Subcategory) error
	UpsertProduct(ctx context.Context, product mainstore.Product, categoryID int64) error
	UpsertVariant(ctx context.Context, variant mainstore.Variant) error
	UpsertImage(ctx context.Context, image mainstore.VariantImage) error
	ApplyInventory(ctx context.Context, inventory mainstore.Inventory) error
}

type stateRepository interface {
	GetState(ctx context.Context, resource string) (State, error)
	SaveState(ctx context.Context, state State) error
	SaveRun(ctx context.Context, run Run) error
}

type fetchFunc[T any] func(ctx context.Context, updatedSince string, cursor *string, perPage int) ([]T, mainstore.PageMeta, error)
type upsertFunc[T any] func(ctx context.Context, item T) error

// Service orchestrates the catalog sync.
type Service struct {
	store   Store
	repo    Repository
	logger  *slog.Logger
	now     func() time.Time
	perPage int
}

func NewService(store Store, repo Repository, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{
		store:   store,
		repo:    repo,
		logger:  logger,
		now:     func() time.Time { return time.Now().UTC() },
		perPage: defaultPerPage,
	}
}

// Run syncs every catalog resource in dependency order.
func (s *Service) Run(ctx context.Context) error {
	started := s.now()
	categoryBySubcategory := make(map[int64]int64)

	if err := s.syncBrands(ctx, started); err != nil {
		return err
	}
	if err := s.syncCategories(ctx, started); err != nil {
		return err
	}
	if err := s.syncSubcategories(ctx, started, categoryBySubcategory); err != nil {
		return err
	}
	if err := s.syncProducts(ctx, started, categoryBySubcategory); err != nil {
		return err
	}
	if err := s.syncVariants(ctx, started); err != nil {
		return err
	}
	if err := s.syncImages(ctx, started); err != nil {
		return err
	}
	if err := s.syncInventory(ctx, started); err != nil {
		return err
	}

	s.logger.Info("sync.run.completed", "started_at", started.UTC().Format(time.RFC3339))
	return nil
}

func (s *Service) syncBrands(ctx context.Context, started time.Time) error {
	return s.sync(ctx, "brands", started, s.store.FetchBrands, s.repo.UpsertBrand)
}

func (s *Service) syncCategories(ctx context.Context, started time.Time) error {
	return s.sync(ctx, "categories", started, s.store.FetchCategories, s.repo.UpsertCategory)
}

func (s *Service) syncSubcategories(
	ctx context.Context,
	started time.Time,
	categoryBySubcategory map[int64]int64,
) error {
	upsert := func(ctx context.Context, item mainstore.Subcategory) error {
		categoryBySubcategory[item.ID] = item.CategoryID
		return s.repo.UpsertSubcategory(ctx, item)
	}
	return s.sync(ctx, "subcategories", started, s.store.FetchSubcategories, upsert)
}

func (s *Service) syncProducts(
	ctx context.Context,
	started time.Time,
	categoryBySubcategory map[int64]int64,
) error {
	upsert := func(ctx context.Context, item mainstore.Product) error {
		return s.repo.UpsertProduct(ctx, item, categoryBySubcategory[item.SubcategoryID])
	}
	return s.sync(ctx, "products", started, s.store.FetchProducts, upsert)
}

func (s *Service) syncVariants(ctx context.Context, started time.Time) error {
	return s.sync(ctx, "variants", started, s.store.FetchVariants, s.repo.UpsertVariant)
}

func (s *Service) syncImages(ctx context.Context, started time.Time) error {
	return s.sync(ctx, "variant-images", started, s.store.FetchVariantImages, s.repo.UpsertImage)
}

func (s *Service) syncInventory(ctx context.Context, started time.Time) error {
	return s.sync(ctx, "inventory", started, s.store.FetchInventory, s.repo.ApplyInventory)
}

func (s *Service) sync[T any](
	ctx context.Context,
	resource string,
	started time.Time,
	fetch fetchFunc[T],
	upsert upsertFunc[T],
) error {
	return syncResource(ctx, s.repo, s.logger, s.now, s.perPage, resource, started, fetch, upsert)
}

func syncResource[T any](
	ctx context.Context,
	repo stateRepository,
	logger *slog.Logger,
	now func() time.Time,
	perPage int,
	resource string,
	started time.Time,
	fetch fetchFunc[T],
	upsert upsertFunc[T],
) error {
	state, err := repo.GetState(ctx, resource)
	if err != nil {
		return fmt.Errorf("sync %s: load state: %w", resource, err)
	}
	state.Resource = resource

	cursor := state.Cursor
	watermark := state.Watermark
	pages, items := 0, 0

	for {
		var cursorPtr *string
		if cursor != "" {
			cursorPtr = &cursor
		}

		data, meta, err := fetch(ctx, watermark, cursorPtr, perPage)
		if err != nil {
			saveFailure(ctx, repo, now, resource, started, state, cursor, pages, items, err)
			return fmt.Errorf("sync %s: fetch: %w", resource, err)
		}

		for _, item := range data {
			if err := upsert(ctx, item); err != nil {
				saveFailure(ctx, repo, now, resource, started, state, cursor, pages, items, err)
				return fmt.Errorf("sync %s: upsert: %w", resource, err)
			}
			items++
		}

		pages++
		if !meta.HasMore || meta.NextCursor == nil || *meta.NextCursor == "" {
			break
		}
		cursor = *meta.NextCursor
	}

	finished := now()
	state.Cursor = ""
	state.Watermark = started.UTC().Format(time.RFC3339)
	state.Status = "success"
	state.LastRunAt = finished.Format(time.RFC3339)
	state.LastSuccessAt = finished.Format(time.RFC3339)
	state.LastError = ""
	state.ItemsProcessed = items

	if err := repo.SaveState(ctx, state); err != nil {
		return fmt.Errorf("sync %s: save state: %w", resource, err)
	}
	if err := repo.SaveRun(ctx, Run{
		Resource:   resource,
		StartedAt:  started.UTC().Format(time.RFC3339),
		FinishedAt: finished.Format(time.RFC3339),
		Status:     "success",
		Pages:      pages,
		Items:      items,
	}); err != nil {
		return fmt.Errorf("sync %s: save run: %w", resource, err)
	}

	logger.Info("sync.resource.completed", "resource", resource, "pages", pages, "items", items)
	return nil
}

func saveFailure(
	ctx context.Context,
	repo stateRepository,
	now func() time.Time,
	resource string,
	started time.Time,
	state State,
	cursor string,
	pages, items int,
	cause error,
) {
	finished := now()
	state.Cursor = cursor
	state.Status = "failed"
	state.LastRunAt = finished.Format(time.RFC3339)
	state.LastError = cause.Error()
	state.ItemsProcessed = items

	_ = repo.SaveState(ctx, state)
	_ = repo.SaveRun(ctx, Run{
		Resource:   resource,
		StartedAt:  started.UTC().Format(time.RFC3339),
		FinishedAt: finished.Format(time.RFC3339),
		Status:     "failed",
		Pages:      pages,
		Items:      items,
		Error:      cause.Error(),
	})
}
