package domain

import "context"

type Repository interface {
	Create(ctx context.Context, example *Example) (*Example, error)
	FindByID(ctx context.Context, id string) (*Example, error)
	List(ctx context.Context, page, perPage int) ([]Example, int, error)
}
