package reviews

import (
	"context"
	"math"
	"strconv"
	"sync"
	"time"

	"github.com/chernandezl0894/afrodita-joyeria-v2/backend/internal/mainstore"
)

// Store reads approved reviews from the main store.
type Store interface {
	FetchReviews(ctx context.Context, reviewType string, productID int64) ([]mainstore.Review, error)
}

// Item is a public review.
type Item struct {
	ID                 int64   `json:"id"`
	Rating             int     `json:"rating"`
	Comment            string  `json:"comment,omitempty"`
	ReviewerName       string  `json:"reviewerName"`
	ReviewerAvatarURL  string  `json:"reviewerAvatarUrl,omitempty"`
	SubmittedAt        *string `json:"submittedAt,omitempty"`
	Source             string  `json:"source,omitempty"`
	IsVerifiedPurchase bool    `json:"isVerifiedPurchase"`
}

// Summary is the aggregate returned to the storefront.
type Summary struct {
	Average float64 `json:"average"`
	Count   int     `json:"count"`
	Items   []Item  `json:"items"`
}

type cacheEntry struct {
	summary Summary
	expires time.Time
}

// Service caches approved reviews to keep product and home pages fast.
type Service struct {
	store Store
	ttl   time.Duration
	now   func() time.Time

	mu    sync.Mutex
	cache map[string]cacheEntry
}

// NewService builds a reviews service with a 1 hour cache.
func NewService(store Store) *Service {
	return &Service{
		store: store,
		ttl:   time.Hour,
		now:   func() time.Time { return time.Now().UTC() },
		cache: make(map[string]cacheEntry),
	}
}

// StoreReviews returns the global store reviews.
func (s *Service) StoreReviews(ctx context.Context) (Summary, error) {
	return s.summary(ctx, "store", 0)
}

// ProductReviews returns the approved reviews for a product.
func (s *Service) ProductReviews(ctx context.Context, productID int64) (Summary, error) {
	return s.summary(ctx, "product", productID)
}

func (s *Service) summary(ctx context.Context, reviewType string, productID int64) (Summary, error) {
	key := reviewType + ":" + strconv.FormatInt(productID, 10)

	s.mu.Lock()
	if entry, ok := s.cache[key]; ok && s.now().Before(entry.expires) {
		s.mu.Unlock()
		return entry.summary, nil
	}
	s.mu.Unlock()

	raw, err := s.store.FetchReviews(ctx, reviewType, productID)
	if err != nil {
		return Summary{}, err
	}

	items := make([]Item, 0, len(raw))
	var total int
	var rated int

	for _, review := range raw {
		if review.Rating > 0 {
			total += review.Rating
			rated++
		}
		items = append(items, Item{
			ID:                 review.ID,
			Rating:             review.Rating,
			Comment:            review.Comment,
			ReviewerName:       review.ReviewerName,
			ReviewerAvatarURL:  review.ReviewerAvatarURL,
			SubmittedAt:        review.SubmittedAt,
			Source:             review.Source,
			IsVerifiedPurchase: review.IsVerifiedPurchase,
		})
	}

	var average float64
	if rated > 0 {
		average = math.Round((float64(total)/float64(rated))*10) / 10
	}

	summary := Summary{Average: average, Count: len(items), Items: items}

	s.mu.Lock()
	s.cache[key] = cacheEntry{summary: summary, expires: s.now().Add(s.ttl)}
	s.mu.Unlock()

	return summary, nil
}
