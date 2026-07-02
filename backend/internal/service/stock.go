package service

import (
	"context"
	"log/slog"
	"time"

	"warehouse/internal/apperr"
	"warehouse/internal/cache"
	"warehouse/internal/model"
	"warehouse/internal/repository"
)

type StockService struct {
	repo  *repository.StockRepo
	cache *cache.Cache
}

func NewStockService(repo *repository.StockRepo, c *cache.Cache) *StockService {
	return &StockService{repo: repo, cache: c}
}

func stockKey(itemID string) string { return "stock:" + itemID }

func (s *StockService) ByItem(ctx context.Context, itemID string) ([]model.StockLine, error) {
	if !s.repo.ItemExists(ctx, itemID) {
		return nil, apperr.ErrNotFound
	}
	var lines []model.StockLine
	if s.cache.GetJSON(ctx, stockKey(itemID), &lines) {
		return lines, nil
	}
	lines, err := s.repo.ListByItem(ctx, itemID)
	if err == nil {
		s.cache.SetJSON(ctx, stockKey(itemID), lines, 60*time.Second)
	}
	return lines, err
}

func (s *StockService) Receive(ctx context.Context, in model.ReceiveInput, user string) error {
	if err := s.checkRefs(ctx, in.ItemID, in.LocationID); err != nil {
		return err
	}
	if err := s.repo.Receive(ctx, in, user); err != nil {
		return err
	}
	s.log("RECEIVE", in.ItemID, in.Qty, user)
	s.invalidate(ctx, in.ItemID)
	return nil
}

func (s *StockService) Transfer(ctx context.Context, in model.TransferInput, user string) error {
	if err := s.checkRefs(ctx, in.ItemID, in.FromLocationID, in.ToLocationID); err != nil {
		return err
	}
	if err := s.repo.Transfer(ctx, in, user); err != nil {
		return err
	}
	s.log("TRANSFER", in.ItemID, in.Qty, user)
	s.invalidate(ctx, in.ItemID)
	return nil
}

func (s *StockService) Issue(ctx context.Context, in model.IssueInput, user string) error {
	if err := s.checkRefs(ctx, in.ItemID, in.LocationID); err != nil {
		return err
	}
	if err := s.repo.Issue(ctx, in, user); err != nil {
		return err
	}
	s.log("ISSUE", in.ItemID, in.Qty, user)
	s.invalidate(ctx, in.ItemID)
	return nil
}

func (s *StockService) Adjust(ctx context.Context, in model.AdjustInput, user string) error {
	if err := s.checkRefs(ctx, in.ItemID, in.LocationID); err != nil {
		return err
	}
	if err := s.repo.Adjust(ctx, in, user); err != nil {
		return err
	}
	s.log("ADJUST", in.ItemID, in.NewQty, user)
	s.invalidate(ctx, in.ItemID)
	return nil
}

func (s *StockService) TransactionsByItem(ctx context.Context, itemID string, page, limit int) ([]model.Transaction, int, error) {
	if !s.repo.ItemExists(ctx, itemID) {
		return nil, 0, apperr.ErrNotFound
	}
	return s.repo.TransactionsByItem(ctx, itemID, page, limit)
}

func (s *StockService) TransactionsGlobal(ctx context.Context, typ, itemID, warehouseID string, page, limit int) ([]model.Transaction, int, error) {
	return s.repo.TransactionsGlobal(ctx, typ, itemID, warehouseID, page, limit)
}

// checkRefs verifies the item and all referenced locations exist.
func (s *StockService) checkRefs(ctx context.Context, itemID string, locationIDs ...string) error {
	if !s.repo.ItemExists(ctx, itemID) {
		return apperr.Wrap(apperr.ErrNotFound, "item not found")
	}
	for _, l := range locationIDs {
		if !s.repo.LocationExists(ctx, l) {
			return apperr.Wrap(apperr.ErrNotFound, "location not found")
		}
	}
	return nil
}

func (s *StockService) invalidate(ctx context.Context, itemID string) {
	s.cache.Del(ctx, stockKey(itemID), statsKey)
}

func (s *StockService) log(action, itemID string, qty int, user string) {
	slog.Info("stock mutation", "action", action, "item_id", itemID, "qty", qty, "user", user)
}
