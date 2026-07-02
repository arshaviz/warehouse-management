// Package handler contains HTTP handlers, request validation, and the router.
package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"warehouse/internal/apperr"
	"warehouse/internal/response"
)

func decode(r *http.Request, dst any) bool {
	return json.NewDecoder(r.Body).Decode(dst) == nil
}

// writeErr centralizes mapping of typed service errors to HTTP status + envelope.
func writeErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, apperr.ErrNotFound):
		response.Error(w, http.StatusNotFound, err.Error())
	case errors.Is(err, apperr.ErrConflict):
		response.Error(w, http.StatusConflict, err.Error())
	case errors.Is(err, apperr.ErrValidation), errors.Is(err, apperr.ErrInsufficient):
		response.Error(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, apperr.ErrUnauthorized):
		response.Error(w, http.StatusUnauthorized, "invalid credentials")
	default:
		slog.Error("internal error", "err", err)
		response.Error(w, http.StatusInternalServerError, "internal server error")
	}
}

// pagination parses ?page & ?limit with sane defaults and caps.
func pagination(r *http.Request) (page, limit int) {
	page, _ = strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ = strconv.Atoi(r.URL.Query().Get("limit"))
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	return page, limit
}

func badInput(w http.ResponseWriter) {
	response.Error(w, http.StatusBadRequest, "invalid request body")
}

func invalid(w http.ResponseWriter, errs []response.FieldError) {
	response.Error(w, http.StatusUnprocessableEntity, "validation failed", errs...)
}
