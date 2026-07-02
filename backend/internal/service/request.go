package service

import (
	"context"

	"warehouse/internal/apperr"
	"warehouse/internal/model"
	"warehouse/internal/repository"
)

type RequestService struct {
	repo  *repository.RequestRepo
	stock *StockService
	items *ItemService
}

func NewRequestService(repo *repository.RequestRepo, stock *StockService, items *ItemService) *RequestService {
	return &RequestService{repo: repo, stock: stock, items: items}
}

func (s *RequestService) Create(ctx context.Context, in model.RequestInput, requestedBy string) (model.Request, error) {
	return s.repo.Create(ctx, in, requestedBy)
}

func (s *RequestService) List(ctx context.Context, status string, page, limit int) ([]model.Request, int, error) {
	return s.repo.List(ctx, status, page, limit)
}

// Approve executes the request's effect, then marks it APPROVED.
// Note: execute-then-mark. A concurrent double-approve of the same row could double-execute;
// add SELECT ... FOR UPDATE (row lock) if multiple reviewers becomes a real scenario.
func (s *RequestService) Approve(ctx context.Context, id, reviewer string) error {
	req, err := s.repo.Get(ctx, id)
	if err != nil {
		return err
	}
	if req.Status != "PENDING" {
		return apperr.Wrap(apperr.ErrConflict, "request already reviewed")
	}

	switch req.Type {
	case "INBOUND":
		err = s.stock.Receive(ctx, model.ReceiveInput{ItemID: req.ItemID, LocationID: req.LocationID, Qty: req.Qty, Note: "request approved"}, reviewer)
	case "OUTBOUND":
		err = s.stock.Issue(ctx, model.IssueInput{ItemID: req.ItemID, LocationID: req.LocationID, Qty: req.Qty, Note: "request approved"}, reviewer)
	case "NEW_ITEM":
		_, err = s.items.Create(ctx, model.ItemInput{SKU: req.SKU, Name: req.ItemName, Category: req.Category, Unit: req.Unit})
	default:
		return apperr.Wrap(apperr.ErrValidation, "unknown request type")
	}
	if err != nil {
		return err // request stays PENDING so it can be retried (e.g. after restock)
	}
	return s.repo.SetStatus(ctx, id, "APPROVED", reviewer)
}

func (s *RequestService) Reject(ctx context.Context, id, reviewer string) error {
	return s.repo.SetStatus(ctx, id, "REJECTED", reviewer)
}
