package application

import (
	"time"

	"go-backend-template/internal/shared/pagination"
)

type CreateExampleRequest struct {
	Name string `json:"name" validate:"required,min=1,max=255"`
}

type ListExamplesRequest struct {
	Page    int `query:"page"`
	PerPage int `query:"per_page"`
}

type ExampleResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ListExamplesResponse struct {
	Items      []ExampleResponse   `json:"items"`
	Pagination pagination.Metadata `json:"pagination"`
}
