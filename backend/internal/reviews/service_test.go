package reviews

import (
	"context"
	"testing"
	"time"

	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/mainstore"
)

type fakeStore struct {
	reviews []mainstore.Review
	calls   int
}

func (f *fakeStore) FetchReviews(context.Context, string, int64) ([]mainstore.Review, error) {
	f.calls++
	return f.reviews, nil
}

func TestStoreReviewsBuildsSummaryAndCaches(t *testing.T) {
	store := &fakeStore{reviews: []mainstore.Review{
		{ID: 1, Rating: 5, ReviewerName: "Ana"},
		{ID: 2, Rating: 4, ReviewerName: "Luis"},
	}}
	service := NewService(store)
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	service.now = func() time.Time { return now }

	summary, err := service.StoreReviews(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if summary.Count != 2 || summary.Average != 4.5 {
		t.Fatalf("unexpected summary: %+v", summary)
	}

	if _, err := service.StoreReviews(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if store.calls != 1 {
		t.Fatalf("expected one store call, got %d", store.calls)
	}

	now = now.Add(2 * time.Hour)
	if _, err := service.StoreReviews(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if store.calls != 2 {
		t.Fatalf("expected cache refresh, got %d calls", store.calls)
	}
}
