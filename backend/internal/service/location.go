package service

import (
	"context"

	"warehouse/internal/cache"
	"warehouse/internal/model"
	"warehouse/internal/repository"
)

// LocationService is a thin layer over the repo (kept for consistent handler->service->repo flow).
type LocationService struct {
	repo  *repository.LocationRepo
	cache *cache.Cache
}

func NewLocationService(repo *repository.LocationRepo, c *cache.Cache) *LocationService {
	return &LocationService{repo: repo, cache: c}
}

func (s *LocationService) List(ctx context.Context) ([]model.Location, error) {
	return s.repo.List(ctx)
}

func (s *LocationService) Create(ctx context.Context, in model.LocationInput) (model.Location, error) {
	l, err := s.repo.Create(ctx, in)
	if err == nil {
		s.cache.Del(ctx, statsKey)
	}
	return l, err
}

func (s *LocationService) Update(ctx context.Context, id string, in model.LocationInput) (model.Location, error) {
	return s.repo.Update(ctx, id, in)
}

func (s *LocationService) Delete(ctx context.Context, id string) error {
	err := s.repo.Delete(ctx, id)
	if err == nil {
		s.cache.Del(ctx, statsKey)
	}
	return err
}
