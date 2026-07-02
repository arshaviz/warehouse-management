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

type RequestHandler struct{ svc *service.RequestService }

func NewRequestHandler(svc *service.RequestService) *RequestHandler { return &RequestHandler{svc} }

func (h *RequestHandler) List(w http.ResponseWriter, r *http.Request) {
	page, limit := pagination(r)
	reqs, total, err := h.svc.List(r.Context(), r.URL.Query().Get("status"), page, limit)
	if err != nil {
		writeErr(w, err)
		return
	}
	response.List(w, "requests retrieved", reqs, response.Meta{Page: page, Limit: limit, Total: total})
}

func (h *RequestHandler) Create(w http.ResponseWriter, r *http.Request) {
	var in model.RequestInput
	if !decode(r, &in) {
		badInput(w)
		return
	}
	if errs := validate.Request(in); len(errs) > 0 {
		invalid(w, errs)
		return
	}
	req, err := h.svc.Create(r.Context(), in, mw.UserFrom(r.Context()).Username)
	if err != nil {
		writeErr(w, err)
		return
	}
	response.OK(w, http.StatusCreated, "request submitted", req)
}

func (h *RequestHandler) Approve(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Approve(r.Context(), chi.URLParam(r, "id"), mw.UserFrom(r.Context()).Username); err != nil {
		writeErr(w, err)
		return
	}
	response.OK(w, http.StatusOK, "request approved", nil)
}

func (h *RequestHandler) Reject(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Reject(r.Context(), chi.URLParam(r, "id"), mw.UserFrom(r.Context()).Username); err != nil {
		writeErr(w, err)
		return
	}
	response.OK(w, http.StatusOK, "request rejected", nil)
}
