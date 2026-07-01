package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/uptrace/bun"

	"go-backend-template/internal/modules/example/domain"
)

type Repository struct {
	db *bun.DB
}

func NewRepository(db *bun.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, example *domain.Example) (*domain.Example, error) {
	model := toModel(*example)
	model.CreatedAt = time.Time{}
	model.UpdatedAt = time.Time{}

	_, err := r.db.NewInsert().
		Model(model).
		Column("name").
		Returning("*").
		Exec(ctx)
	if err != nil {
		return nil, err
	}

	created := toDomain(*model)
	return &created, nil
}

func (r *Repository) FindByID(ctx context.Context, id string) (*domain.Example, error) {
	var model exampleModel
	err := r.db.NewSelect().
		Model(&model).
		Where("id = ?", id).
		Where("deleted_at IS NULL").
		Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrExampleNotFound
		}
		return nil, err
	}

	example := toDomain(model)
	return &example, nil
}

func (r *Repository) List(ctx context.Context, page, perPage int) ([]domain.Example, int, error) {
	var models []exampleModel
	offset := (page - 1) * perPage

	total, err := r.db.NewSelect().
		Model((*exampleModel)(nil)).
		Where("deleted_at IS NULL").
		Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	err = r.db.NewSelect().
		Model(&models).
		Where("deleted_at IS NULL").
		Order("created_at DESC").
		Limit(perPage).
		Offset(offset).
		Scan(ctx)
	if err != nil {
		return nil, 0, err
	}

	examples := make([]domain.Example, 0, len(models))
	for _, model := range models {
		examples = append(examples, toDomain(model))
	}

	return examples, total, nil
}
