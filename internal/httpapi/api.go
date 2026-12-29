// Package httpapi menyediakan REST/JSON API di atas package service.
package httpapi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"indonesia-regions-api/docs"
	"indonesia-regions-api/internal/service"
)

const maxBodyBytes = 4 << 10 // 4 KB cukup untuk body validasi

// New membuat http.Handler dengan semua route API.
func New(svc *service.Service) http.Handler {
	h := &handler{svc: svc}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", h.health)

	mux.HandleFunc("GET /v1/provinces", h.listProvinces)
	mux.HandleFunc("GET /v1/provinces/{code}", h.getProvince)
	mux.HandleFunc("GET /v1/provinces/{code}/regencies", h.listRegenciesOfProvince)

	mux.HandleFunc("GET /v1/regencies", h.listRegencies)
	mux.HandleFunc("GET /v1/regencies/{code}", h.getRegency)
	mux.HandleFunc("GET /v1/regencies/{code}/districts", h.listDistrictsOfRegency)

	mux.HandleFunc("GET /v1/districts/{code}", h.getDistrict)

	mux.HandleFunc("GET /v1/postal-codes/{postal_code}", h.getPostalCode)

	mux.HandleFunc("POST /v1/validate/region", h.validateRegion)
	mux.HandleFunc("POST /v1/validate/postal-code", h.validatePostalCode)

	mux.HandleFunc("GET /openapi.yaml", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
		_, _ = w.Write(docs.OpenAPI)
	})
	mux.HandleFunc("GET /docs", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(docs.DocsPage)
	})

	return mux
}

type handler struct {
	svc *service.Service
}

// ---------- helpers ----------

type envelope struct {
	Data any `json:"data"`
}

type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("gagal menulis response: %v", err)
	}
}

func writeData(w http.ResponseWriter, v any) {
	writeJSON(w, http.StatusOK, envelope{Data: v})
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrNotFound):
		writeJSON(w, http.StatusNotFound, errorBody{errorDetail{"not_found", "data tidak ditemukan"}})
	case errors.Is(err, service.ErrInvalid):
		writeJSON(w, http.StatusBadRequest, errorBody{errorDetail{"invalid_argument", "input tidak valid"}})
	default:
		log.Printf("internal error: %v", err)
		writeJSON(w, http.StatusInternalServerError, errorBody{errorDetail{"internal", "terjadi kesalahan di server"}})
	}
}

// decodeBody membaca JSON body dengan batas ukuran dan menolak field yang tidak dikenal.
func decodeBody(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		writeJSON(w, http.StatusBadRequest, errorBody{errorDetail{"invalid_body", "body JSON tidak valid"}})
		return false
	}
	return true
}

// ---------- handlers ----------

func (h *handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *handler) listProvinces(w http.ResponseWriter, _ *http.Request) {
	writeData(w, h.svc.Provinces())
}

func (h *handler) getProvince(w http.ResponseWriter, r *http.Request) {
	p, err := h.svc.Province(r.PathValue("code"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, p)
}

func (h *handler) listRegenciesOfProvince(w http.ResponseWriter, r *http.Request) {
	regs, err := h.svc.Regencies(r.PathValue("code"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, regs)
}

func (h *handler) listRegencies(w http.ResponseWriter, r *http.Request) {
	regs, err := h.svc.Regencies(r.URL.Query().Get("province_code"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, regs)
}

func (h *handler) getRegency(w http.ResponseWriter, r *http.Request) {
	reg, err := h.svc.Regency(r.PathValue("code"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, reg)
}

func (h *handler) listDistrictsOfRegency(w http.ResponseWriter, r *http.Request) {
	dists, err := h.svc.Districts(r.PathValue("code"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, dists)
}

func (h *handler) getDistrict(w http.ResponseWriter, r *http.Request) {
	d, err := h.svc.District(r.PathValue("code"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, d)
}

func (h *handler) getPostalCode(w http.ResponseWriter, r *http.Request) {
	locs, err := h.svc.PostalCodeLocations(r.PathValue("postal_code"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, locs)
}

// validate* selalu 200 OK; hasil "tidak valid" ada di field valid/errors.
func (h *handler) validateRegion(w http.ResponseWriter, r *http.Request) {
	var in service.RegionCheck
	if !decodeBody(w, r, &in) {
		return
	}
	writeData(w, h.svc.ValidateRegion(in))
}

func (h *handler) validatePostalCode(w http.ResponseWriter, r *http.Request) {
	var in service.PostalCheck
	if !decodeBody(w, r, &in) {
		return
	}
	writeData(w, h.svc.ValidatePostalCode(in))
}
