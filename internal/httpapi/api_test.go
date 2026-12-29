package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"indonesia-regions-api/internal/data"
	"indonesia-regions-api/internal/service"
)

func newHandler(t *testing.T) http.Handler {
	t.Helper()
	store, err := data.Load()
	if err != nil {
		t.Fatalf("load store: %v", err)
	}
	return New(service.New(store))
}

func do(t *testing.T, h http.Handler, method, path, body string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	var m map[string]any
	if rec.Body.Len() > 0 && strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") {
		if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
			t.Fatalf("respons bukan JSON: %v (%s)", err, rec.Body.String())
		}
	}
	return rec.Code, m
}

func TestGetEndpoints(t *testing.T) {
	h := newHandler(t)

	cases := []struct {
		path string
		want int
	}{
		{"/healthz", 200},
		{"/v1/provinces", 200},
		{"/v1/provinces/11", 200},
		{"/v1/provinces/99", 404},
		{"/v1/provinces/11/regencies", 200},
		{"/v1/regencies", 200},
		{"/v1/regencies?province_code=11", 200},
		{"/v1/regencies?province_code=99", 404},
		{"/v1/regencies/11.01", 200},
		{"/v1/regencies/11.01/districts", 200},
		{"/v1/districts/11.01.01", 200},
		{"/v1/districts/99.99.99", 404},
		{"/v1/postal-codes/10110", 200},
		{"/v1/postal-codes/00000", 404},
		{"/v1/postal-codes/abc", 400},
		{"/openapi.yaml", 200},
		{"/docs", 200},
	}
	for _, c := range cases {
		code, _ := do(t, h, http.MethodGet, c.path, "")
		if code != c.want {
			t.Errorf("GET %s = %d, want %d", c.path, code, c.want)
		}
	}
}

func TestListCounts(t *testing.T) {
	h := newHandler(t)
	_, m := do(t, h, http.MethodGet, "/v1/provinces", "")
	if n := len(m["data"].([]any)); n != 38 {
		t.Fatalf("provinces = %d, want 38", n)
	}
}

func TestErrorShape(t *testing.T) {
	h := newHandler(t)
	_, m := do(t, h, http.MethodGet, "/v1/provinces/99", "")
	e := m["error"].(map[string]any)
	if e["code"] != "not_found" {
		t.Fatalf("error code = %v", e["code"])
	}
}

func TestValidateRegion(t *testing.T) {
	h := newHandler(t)
	cases := []struct {
		name, body string
		want       bool
	}{
		{"benar", `{"province_code":"11","regency_code":"11.01","district_code":"11.01.01"}`, true},
		{"provinsi saja", `{"province_code":"11"}`, true},
		{"kabupaten salah provinsi", `{"province_code":"12","regency_code":"11.01"}`, false},
		{"kecamatan salah kabupaten", `{"province_code":"11","regency_code":"11.02","district_code":"11.01.01"}`, false},
		{"provinsi kosong", `{}`, false},
		{"kode tidak ada", `{"province_code":"99"}`, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			code, m := do(t, h, http.MethodPost, "/v1/validate/region", c.body)
			if code != 200 {
				t.Fatalf("status = %d", code)
			}
			if got := m["data"].(map[string]any)["valid"]; got != c.want {
				t.Fatalf("valid = %v, want %v", got, c.want)
			}
		})
	}
}

func TestValidatePostalCode(t *testing.T) {
	h := newHandler(t)

	_, m := do(t, h, http.MethodPost, "/v1/validate/postal-code", `{"postal_code":"10110"}`)
	d := m["data"].(map[string]any)
	if d["valid"] != true || len(d["matches"].([]any)) == 0 {
		t.Fatalf("10110 harus valid: %v", d)
	}

	_, m = do(t, h, http.MethodPost, "/v1/validate/postal-code", `{"postal_code":"10110","province_code":"99"}`)
	if m["data"].(map[string]any)["valid"] != false {
		t.Fatal("filter provinsi salah harus invalid")
	}

	_, m = do(t, h, http.MethodPost, "/v1/validate/postal-code", `{"postal_code":"1234"}`)
	if m["data"].(map[string]any)["valid"] != false {
		t.Fatal("format salah harus invalid")
	}
}

func TestBadBody(t *testing.T) {
	h := newHandler(t)
	code, _ := do(t, h, http.MethodPost, "/v1/validate/region", `{"province_code":"11","unknown":1}`)
	if code != 400 {
		t.Fatalf("field tidak dikenal harus 400, dapat %d", code)
	}
	code, _ = do(t, h, http.MethodPost, "/v1/validate/region", `not json`)
	if code != 400 {
		t.Fatalf("json rusak harus 400, dapat %d", code)
	}
}
