package shipping

import (
	"context"
	"sync"
	"time"

	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/mainstore"
)

// Store exposes the shipping address tree from the main store.
type Store interface {
	GetAddresses(ctx context.Context) ([]mainstore.AddressCountry, error)
}

// Service caches the shipping address tree to avoid hitting the main store on every checkout.
type Service struct {
	store Store
	ttl   time.Duration
	now   func() time.Time

	mu       sync.Mutex
	cached   []mainstore.AddressCountry
	cachedAt time.Time
}

// NewService builds a shipping service with a 1 hour cache.
func NewService(store Store) *Service {
	return &Service{
		store: store,
		ttl:   time.Hour,
		now:   func() time.Time { return time.Now().UTC() },
	}
}

// Addresses returns the cached shipping address tree, refreshing it when stale.
func (s *Service) Addresses(ctx context.Context) ([]mainstore.AddressCountry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.cached) > 0 && s.now().Sub(s.cachedAt) < s.ttl {
		return s.cached, nil
	}

	countries, err := s.store.GetAddresses(ctx)
	if err != nil {
		return nil, err
	}

	s.cached = countries
	s.cachedAt = s.now()
	return countries, nil
}
