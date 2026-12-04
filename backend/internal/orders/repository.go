package orders

import "context"

// Repository persists local checkout orders.
type Repository interface {
	Create(ctx context.Context, order Order) error
	GetByID(ctx context.Context, id string) (Order, error)
	GetByToken(ctx context.Context, token string) (Order, error)
	Update(ctx context.Context, order Order) error
}
