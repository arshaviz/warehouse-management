package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	mw "warehouse/internal/middleware"
	"warehouse/internal/model"
	"warehouse/internal/response"
	"warehouse/internal/service"
	"warehouse/internal/validate"
)

type StockHandler struct{ svc *service.StockService }

func NewStockHandler(svc *service.StockService) *StockHandler { return &StockHandler{svc} }

func (h *StockHandler) ByItem(w http.ResponseWriter, r *http.Request) {
	lines, err := h.svc.ByItem(r.Context(), chi.URLParam(r, "item_id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	response.OK(w, http.StatusOK, "stock retrieved", lines)
}

func (h *StockHandler) TransactionsByItem(w http.ResponseWriter, r *http.Request) {
	page, limit := pagination(r)
	txs, total, err := h.svc.TransactionsByItem(r.Context(), chi.URLParam(r, "item_id"), page, limit)
	if err != nil {
		writeErr(w, err)
		return
	}
	response.List(w, "transactions retrieved", txs, response.Meta{Page: page, Limit: limit, Total: total})
}

func (h *StockHandler) Global(w http.ResponseWriter, r *http.Request) {
	page, limit := pagination(r)
	q := r.URL.Query()
	txs, total, err := h.svc.TransactionsGlobal(r.Context(), q.Get("type"), q.Get("item_id"), q.Get("warehouse_id"), page, limit)
	if err != nil {
		writeErr(w, err)
		return
	}
	response.List(w, "transactions retrieved", txs, response.Meta{Page: page, Limit: limit, Total: total})
}

func (h *StockHandler) Receive(w http.ResponseWriter, r *http.Request) {
	var in model.ReceiveInput
	if !decode(r, &in) {
		badInput(w)
		return
	}
	if errs := validate.Receive(in); len(errs) > 0 {
		invalid(w, errs)
		return
	}
	if err := h.svc.Receive(r.Context(), in, mw.UserFrom(r.Context()).Username); err != nil {
		writeErr(w, err)
		return
	}
	response.OK(w, http.StatusOK, "stock received", nil)
}

func (h *StockHandler) Transfer(w http.ResponseWriter, r *http.Request) {
	var in model.TransferInput
	if !decode(r, &in) {
		badInput(w)
		return
	}
	if errs := validate.Transfer(in); len(errs) > 0 {
		invalid(w, errs)
		return
	}
	if err := h.svc.Transfer(r.Context(), in, mw.UserFrom(r.Context()).Username); err != nil {
		writeErr(w, err)
		return
	}
	response.OK(w, http.StatusOK, "stock transferred", nil)
}

func (h *StockHandler) Issue(w http.ResponseWriter, r *http.Request) {
	var in model.IssueInput
	if !decode(r, &in) {
		badInput(w)
		return
	}
	if errs := validate.Issue(in); len(errs) > 0 {
		invalid(w, errs)
		return
	}
	if err := h.svc.Issue(r.Context(), in, mw.UserFrom(r.Context()).Username); err != nil {
		writeErr(w, err)
		return
	}
	response.OK(w, http.StatusOK, "stock issued", nil)
}

func (h *StockHandler) Adjust(w http.ResponseWriter, r *http.Request) {
	var in model.AdjustInput
	if !decode(r, &in) {
		badInput(w)
		return
	}
	if errs := validate.Adjust(in); len(errs) > 0 {
		invalid(w, errs)
		return
	}
	if err := h.svc.Adjust(r.Context(), in, mw.UserFrom(r.Context()).Username); err != nil {
		writeErr(w, err)
		return
	}
	response.OK(w, http.StatusOK, "stock adjusted", nil)
}
