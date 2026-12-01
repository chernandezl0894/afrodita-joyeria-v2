package shipping

import (
	"context"
	"testing"
	"time"

	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/mainstore"
)

type fakeStore struct {
	countries []mainstore.AddressCountry
	calls     int
}

func (f *fakeStore) GetAddresses(context.Context) ([]mainstore.AddressCountry, error) {
	f.calls++
	return f.countries, nil
}

func TestAddresses_CachesResult(t *testing.T) {
	store := &fakeStore{countries: []mainstore.AddressCountry{{ID: 1, Name: "Perú"}}}
	service := NewService(store)
	service.now = func() time.Time { return time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC) }

	for i := 0; i < 3; i++ {
		countries, err := service.Addresses(context.Background())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(countries) != 1 {
			t.Fatalf("expected 1 country, got %d", len(countries))
		}
	}

	if store.calls != 1 {
		t.Fatalf("expected 1 store call, got %d", store.calls)
	}
}

func TestAddresses_RefreshesCacheWhenStale(t *testing.T) {
	store := &fakeStore{countries: []mainstore.AddressCountry{{ID: 1}}}
	service := NewService(store)
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return now }

	if _, err := service.Addresses(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	now = now.Add(2 * time.Hour)
	store.countries = []mainstore.AddressCountry{{ID: 1}, {ID: 2}}
	if _, err := service.Addresses(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if store.calls != 2 {
		t.Fatalf("expected 2 store calls, got %d", store.calls)
	}
	if len(service.cached) != 2 {
		t.Fatalf("expected refreshed cache with 2 countries, got %d", len(service.cached))
	}
}
