package service

import (
	"context"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"indonesia-regions-api/internal/data"
	regionv1 "indonesia-regions-api/internal/pb/region/v1"
)

func newService(t *testing.T) *RegionService {
	t.Helper()
	store, err := data.Load()
	if err != nil {
		t.Fatalf("load store: %v", err)
	}
	return New(store)
}

func TestGetEndpoints(t *testing.T) {
	svc := newService(t)
	ctx := context.Background()

	p, err := svc.GetProvince(ctx, &regionv1.GetProvinceRequest{Code: "11"})
	if err != nil || p.GetProvince().GetName() != "Aceh" {
		t.Fatalf("GetProvince 11: %v %v", p, err)
	}

	r, err := svc.GetRegency(ctx, &regionv1.GetRegencyRequest{Code: "11.01"})
	if err != nil || r.GetRegency().GetProvinceCode() != "11" {
		t.Fatalf("GetRegency 11.01: %v %v", r, err)
	}

	d, err := svc.GetDistrict(ctx, &regionv1.GetDistrictRequest{Code: "11.01.01"})
	if err != nil || d.GetDistrict().GetRegencyCode() != "11.01" {
		t.Fatalf("GetDistrict 11.01.01: %v %v", d, err)
	}

	pc, err := svc.GetPostalCode(ctx, &regionv1.GetPostalCodeRequest{PostalCode: "10110"})
	if err != nil || len(pc.GetLocations()) == 0 {
		t.Fatalf("GetPostalCode 10110: %v %v", pc, err)
	}

	assertCode(t, errOf(svc.GetProvince(ctx, &regionv1.GetProvinceRequest{Code: "99"})), codes.NotFound)
	assertCode(t, errOf(svc.GetProvince(ctx, &regionv1.GetProvinceRequest{})), codes.InvalidArgument)
	assertCode(t, errOf(svc.GetPostalCode(ctx, &regionv1.GetPostalCodeRequest{PostalCode: "abc"})), codes.InvalidArgument)
	assertCode(t, errOf(svc.GetPostalCode(ctx, &regionv1.GetPostalCodeRequest{PostalCode: "00000"})), codes.NotFound)
}

func TestListEndpoints(t *testing.T) {
	svc := newService(t)
	ctx := context.Background()

	provs, _ := svc.ListProvinces(ctx, &regionv1.ListProvincesRequest{})
	if len(provs.GetProvinces()) != 38 {
		t.Fatalf("ListProvinces = %d, want 38", len(provs.GetProvinces()))
	}

	regs, err := svc.ListRegencies(ctx, &regionv1.ListRegenciesRequest{ProvinceCode: "11"})
	if err != nil || len(regs.GetRegencies()) == 0 {
		t.Fatalf("ListRegencies 11: %v", err)
	}
	assertCode(t, errOf(svc.ListRegencies(ctx, &regionv1.ListRegenciesRequest{ProvinceCode: "99"})), codes.NotFound)

	dists, err := svc.ListDistricts(ctx, &regionv1.ListDistrictsRequest{RegencyCode: "11.01"})
	if err != nil || len(dists.GetDistricts()) == 0 {
		t.Fatalf("ListDistricts 11.01: %v", err)
	}
}

func TestValidateRegion(t *testing.T) {
	svc := newService(t)
	ctx := context.Background()

	cases := []struct {
		name string
		req  *regionv1.ValidateRegionRequest
		want bool
	}{
		{"hierarki benar", &regionv1.ValidateRegionRequest{ProvinceCode: "11", RegencyCode: "11.01", DistrictCode: "11.01.01"}, true},
		{"provinsi saja", &regionv1.ValidateRegionRequest{ProvinceCode: "11"}, true},
		{"kabupaten bukan milik provinsi", &regionv1.ValidateRegionRequest{ProvinceCode: "12", RegencyCode: "11.01"}, false},
		{"kecamatan bukan milik kabupaten", &regionv1.ValidateRegionRequest{ProvinceCode: "11", RegencyCode: "11.02", DistrictCode: "11.01.01"}, false},
		{"kecamatan tanpa kabupaten, provinsi salah", &regionv1.ValidateRegionRequest{ProvinceCode: "12", DistrictCode: "11.01.01"}, false},
		{"provinsi kosong", &regionv1.ValidateRegionRequest{}, false},
		{"kode tidak ada", &regionv1.ValidateRegionRequest{ProvinceCode: "99"}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := svc.ValidateRegion(ctx, tc.req)
			if err != nil {
				t.Fatalf("unexpected rpc error: %v", err)
			}
			if resp.GetValid() != tc.want {
				t.Fatalf("valid = %v, want %v (errors: %v)", resp.GetValid(), tc.want, resp.GetErrors())
			}
		})
	}
}

func TestValidatePostalCode(t *testing.T) {
	svc := newService(t)
	ctx := context.Background()

	resp, _ := svc.ValidatePostalCode(ctx, &regionv1.ValidatePostalCodeRequest{PostalCode: "10110"})
	if !resp.GetValid() || len(resp.GetMatches()) == 0 {
		t.Fatalf("10110 tanpa filter harus valid: %v", resp)
	}

	first := resp.GetMatches()[0]
	resp, _ = svc.ValidatePostalCode(ctx, &regionv1.ValidatePostalCodeRequest{
		PostalCode: "10110", ProvinceCode: first.GetProvinceCode(), RegencyCode: first.GetRegencyCode(),
	})
	if !resp.GetValid() {
		t.Fatalf("10110 dengan filter yang benar harus valid: %v", resp.GetErrors())
	}

	resp, _ = svc.ValidatePostalCode(ctx, &regionv1.ValidatePostalCodeRequest{PostalCode: "10110", ProvinceCode: "99"})
	if resp.GetValid() {
		t.Fatal("filter provinsi salah harus invalid")
	}

	for _, bad := range []string{"", "1234", "123456", "abcde"} {
		resp, _ = svc.ValidatePostalCode(ctx, &regionv1.ValidatePostalCodeRequest{PostalCode: bad})
		if resp.GetValid() {
			t.Fatalf("%q harus invalid", bad)
		}
	}

	resp, _ = svc.ValidatePostalCode(ctx, &regionv1.ValidatePostalCodeRequest{PostalCode: "00000"})
	if resp.GetValid() {
		t.Fatal("kode pos tidak terdaftar harus invalid")
	}
}

func errOf[T any](_ T, err error) error { return err }

func assertCode(t *testing.T, err error, want codes.Code) {
	t.Helper()
	if got := status.Code(err); got != want {
		t.Fatalf("code = %v (err=%v), want %v", got, err, want)
	}
}
