package application

import (
	"context"
	"errors"
	"strings"

	"go-backend-template/internal/modules/example/domain"
	apperrors "go-backend-template/internal/shared/errors"
	"go-backend-template/internal/shared/pagination"
)

type Service struct {
	repo domain.Repository
}

func NewService(repo domain.Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, req CreateExampleRequest) (ExampleResponse, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return ExampleResponse{}, apperrors.ErrBadRequest.WithMessage("name is required")
	}

	example, err := s.repo.Create(ctx, &domain.Example{Name: name})
	if err != nil {
		return ExampleResponse{}, err
	}

	return toResponse(*example), nil
}

func (s *Service) GetByID(ctx context.Context, id string) (ExampleResponse, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return ExampleResponse{}, apperrors.ErrBadRequest.WithMessage("id is required")
	}

	example, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, domain.ErrExampleNotFound) {
			return ExampleResponse{}, apperrors.ErrNotFound.WithMessage("example not found")
		}
		return ExampleResponse{}, err
	}

	return toResponse(*example), nil
}

func (s *Service) List(ctx context.Context, req ListExamplesRequest) (ListExamplesResponse, error) {
	page := pagination.NewRequest(req.Page, req.PerPage)
	examples, total, err := s.repo.List(ctx, page.Page, page.PerPage)
	if err != nil {
		return ListExamplesResponse{}, err
	}

	items := make([]ExampleResponse, 0, len(examples))
	for _, example := range examples {
		items = append(items, toResponse(example))
	}

	return ListExamplesResponse{
		Items:      items,
		Pagination: pagination.NewMetadata(page, total),
	}, nil
}

func toResponse(example domain.Example) ExampleResponse {
	return ExampleResponse{
		ID:        example.ID,
		Name:      example.Name,
		CreatedAt: example.CreatedAt,
		UpdatedAt: example.UpdatedAt,
	}
}
