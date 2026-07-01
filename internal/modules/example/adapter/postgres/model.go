package postgres

import (
	"time"

	"github.com/uptrace/bun"

	"go-backend-template/internal/modules/example/domain"
)

type exampleModel struct {
	bun.BaseModel `bun:"table:examples"`

	ID        string     `bun:"id,pk,type:uuid"`
	Name      string     `bun:"name,notnull"`
	CreatedAt time.Time  `bun:"created_at,nullzero,notnull,default:current_timestamp"`
	UpdatedAt time.Time  `bun:"updated_at,nullzero,notnull,default:current_timestamp"`
	DeletedAt *time.Time `bun:"deleted_at,soft_delete,nullzero"`
}

func toModel(example domain.Example) *exampleModel {
	return &exampleModel{
		ID:        example.ID,
		Name:      example.Name,
		CreatedAt: example.CreatedAt,
		UpdatedAt: example.UpdatedAt,
		DeletedAt: example.DeletedAt,
	}
}

func toDomain(model exampleModel) domain.Example {
	return domain.Example{
		ID:        model.ID,
		Name:      model.Name,
		CreatedAt: model.CreatedAt,
		UpdatedAt: model.UpdatedAt,
		DeletedAt: model.DeletedAt,
	}
}
