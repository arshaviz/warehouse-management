package service

import (
	"context"
	"time"

	"warehouse/internal/cache"
	"warehouse/internal/model"
	"warehouse/internal/repository"
)

const statsKey = "stats"

type ItemService struct {
	repo  *repository.ItemRepo
	cache *cache.Cache
}

func NewItemService(repo *repository.ItemRepo, c *cache.Cache) *ItemService {
	return &ItemService{repo: repo, cache: c}
}

func (s *ItemService) List(ctx context.Context, f model.ItemFilter) ([]model.Item, int, error) {
	return s.repo.List(ctx, f)
}

func (s *ItemService) Get(ctx context.Context, id string) (model.Item, error) {
	return s.repo.Get(ctx, id)
}

func (s *ItemService) Create(ctx context.Context, in model.ItemInput) (model.Item, error) {
	it, err := s.repo.Create(ctx, in)
	if err == nil {
		s.cache.Del(ctx, statsKey)
	}
	return it, err
}

func (s *ItemService) Update(ctx context.Context, id string, in model.ItemInput) (model.Item, error) {
	it, err := s.repo.Update(ctx, id, in)
	if err == nil {
		s.cache.Del(ctx, statsKey)
	}
	return it, err
}

func (s *ItemService) Delete(ctx context.Context, id string) error {
	err := s.repo.SoftDelete(ctx, id)
	if err == nil {
		s.cache.Del(ctx, statsKey)
	}
	return err
}

func (s *ItemService) Stats(ctx context.Context) (model.Stats, error) {
	var st model.Stats
	if s.cache.GetJSON(ctx, statsKey, &st) {
		return st, nil
	}
	st, err := s.repo.Stats(ctx)
	if err == nil {
		s.cache.SetJSON(ctx, statsKey, st, 60*time.Second)
	}
	return st, err
}
