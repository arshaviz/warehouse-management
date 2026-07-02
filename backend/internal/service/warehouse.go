package service

import (
	"context"

	"warehouse/internal/model"
	"warehouse/internal/repository"
)

// WarehouseService keeps the handler->service->repo flow consistent for branch CRUD.
type WarehouseService struct{ repo *repository.WarehouseRepo }

func NewWarehouseService(repo *repository.WarehouseRepo) *WarehouseService {
	return &WarehouseService{repo}
}

func (s *WarehouseService) List(ctx context.Context) ([]model.Warehouse, error) {
	return s.repo.List(ctx)
}

func (s *WarehouseService) Create(ctx context.Context, in model.WarehouseInput) (model.Warehouse, error) {
	return s.repo.Create(ctx, in)
}

func (s *WarehouseService) Update(ctx context.Context, id string, in model.WarehouseInput) (model.Warehouse, error) {
	return s.repo.Update(ctx, id, in)
}

func (s *WarehouseService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}
