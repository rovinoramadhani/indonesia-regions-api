// Package service berisi implementasi RegionService (gRPC).
package service

import (
	"context"
	"regexp"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"indonesia-regions-api/internal/data"
	regionv1 "indonesia-regions-api/internal/pb/region/v1"
)

var postalCodeRe = regexp.MustCompile(`^\d{5}$`)

// RegionService mengimplementasikan regionv1.RegionServiceServer.
type RegionService struct {
	regionv1.UnimplementedRegionServiceServer

	store *data.Store
}

func New(store *data.Store) *RegionService {
	return &RegionService{store: store}
}

// ---------- Get ----------

func (s *RegionService) GetProvince(_ context.Context, req *regionv1.GetProvinceRequest) (*regionv1.GetProvinceResponse, error) {
	if req.GetCode() == "" {
		return nil, status.Error(codes.InvalidArgument, "code wajib diisi")
	}
	p, ok := s.store.Province(req.GetCode())
	if !ok {
		return nil, status.Errorf(codes.NotFound, "provinsi %q tidak ditemukan", req.GetCode())
	}
	return &regionv1.GetProvinceResponse{Province: toProvince(p)}, nil
}

func (s *RegionService) GetRegency(_ context.Context, req *regionv1.GetRegencyRequest) (*regionv1.GetRegencyResponse, error) {
	if req.GetCode() == "" {
		return nil, status.Error(codes.InvalidArgument, "code wajib diisi")
	}
	r, ok := s.store.Regency(req.GetCode())
	if !ok {
		return nil, status.Errorf(codes.NotFound, "kabupaten/kota %q tidak ditemukan", req.GetCode())
	}
	return &regionv1.GetRegencyResponse{Regency: toRegency(r)}, nil
}

func (s *RegionService) GetDistrict(_ context.Context, req *regionv1.GetDistrictRequest) (*regionv1.GetDistrictResponse, error) {
	if req.GetCode() == "" {
		return nil, status.Error(codes.InvalidArgument, "code wajib diisi")
	}
	d, ok := s.store.District(req.GetCode())
	if !ok {
		return nil, status.Errorf(codes.NotFound, "kecamatan %q tidak ditemukan", req.GetCode())
	}
	return &regionv1.GetDistrictResponse{District: toDistrict(d)}, nil
}

func (s *RegionService) GetPostalCode(_ context.Context, req *regionv1.GetPostalCodeRequest) (*regionv1.GetPostalCodeResponse, error) {
	if !postalCodeRe.MatchString(req.GetPostalCode()) {
		return nil, status.Error(codes.InvalidArgument, "postal_code harus 5 digit angka")
	}
	locs := s.store.PostalCodes(req.GetPostalCode())
	if len(locs) == 0 {
		return nil, status.Errorf(codes.NotFound, "kode pos %q tidak ditemukan", req.GetPostalCode())
	}
	return &regionv1.GetPostalCodeResponse{Locations: toPostalCodes(locs)}, nil
}

// ---------- List ----------

func (s *RegionService) ListProvinces(_ context.Context, _ *regionv1.ListProvincesRequest) (*regionv1.ListProvincesResponse, error) {
	provs := s.store.Provinces()
	out := make([]*regionv1.Province, 0, len(provs))
	for _, p := range provs {
		out = append(out, toProvince(p))
	}
	return &regionv1.ListProvincesResponse{Provinces: out}, nil
}

func (s *RegionService) ListRegencies(_ context.Context, req *regionv1.ListRegenciesRequest) (*regionv1.ListRegenciesResponse, error) {
	if pc := req.GetProvinceCode(); pc != "" {
		if _, ok := s.store.Province(pc); !ok {
			return nil, status.Errorf(codes.NotFound, "provinsi %q tidak ditemukan", pc)
		}
	}
	regs := s.store.Regencies(req.GetProvinceCode())
	out := make([]*regionv1.Regency, 0, len(regs))
	for _, r := range regs {
		out = append(out, toRegency(r))
	}
	return &regionv1.ListRegenciesResponse{Regencies: out}, nil
}

func (s *RegionService) ListDistricts(_ context.Context, req *regionv1.ListDistrictsRequest) (*regionv1.ListDistrictsResponse, error) {
	if rc := req.GetRegencyCode(); rc != "" {
		if _, ok := s.store.Regency(rc); !ok {
			return nil, status.Errorf(codes.NotFound, "kabupaten/kota %q tidak ditemukan", rc)
		}
	}
	dists := s.store.Districts(req.GetRegencyCode())
	out := make([]*regionv1.District, 0, len(dists))
	for _, d := range dists {
		out = append(out, toDistrict(d))
	}
	return &regionv1.ListDistrictsResponse{Districts: out}, nil
}

// ---------- Validate ----------

// ValidateRegion memeriksa hierarki provinsi → kabupaten/kota → kecamatan.
// Kesalahan dilaporkan di response (valid=false), bukan sebagai error RPC.
func (s *RegionService) ValidateRegion(_ context.Context, req *regionv1.ValidateRegionRequest) (*regionv1.ValidateRegionResponse, error) {
	var errs []*regionv1.FieldError

	pc, rc, dc := req.GetProvinceCode(), req.GetRegencyCode(), req.GetDistrictCode()

	if pc == "" {
		errs = append(errs, fieldErr("province_code", "wajib diisi"))
	} else if _, ok := s.store.Province(pc); !ok {
		errs = append(errs, fieldErr("province_code", "provinsi tidak ditemukan"))
	}

	if rc != "" {
		reg, ok := s.store.Regency(rc)
		switch {
		case !ok:
			errs = append(errs, fieldErr("regency_code", "kabupaten/kota tidak ditemukan"))
		case pc != "" && reg.ProvinceCode != pc:
			errs = append(errs, fieldErr("regency_code", "kabupaten/kota tidak berada di provinsi tersebut"))
		}
	}

	if dc != "" {
		dist, ok := s.store.District(dc)
		switch {
		case !ok:
			errs = append(errs, fieldErr("district_code", "kecamatan tidak ditemukan"))
		case rc != "" && dist.RegencyCode != rc:
			errs = append(errs, fieldErr("district_code", "kecamatan tidak berada di kabupaten/kota tersebut"))
		case rc == "" && pc != "":
			// Kabupaten tidak diisi: pastikan kecamatan tetap berada di provinsi tersebut.
			if reg, ok := s.store.Regency(dist.RegencyCode); ok && reg.ProvinceCode != pc {
				errs = append(errs, fieldErr("district_code", "kecamatan tidak berada di provinsi tersebut"))
			}
		}
	}

	return &regionv1.ValidateRegionResponse{Valid: len(errs) == 0, Errors: errs}, nil
}

// ValidatePostalCode memeriksa format dan keberadaan kode pos, serta
// kecocokan dengan filter wilayah (opsional).
func (s *RegionService) ValidatePostalCode(_ context.Context, req *regionv1.ValidatePostalCodeRequest) (*regionv1.ValidatePostalCodeResponse, error) {
	var errs []*regionv1.FieldError

	if !postalCodeRe.MatchString(req.GetPostalCode()) {
		errs = append(errs, fieldErr("postal_code", "harus 5 digit angka"))
		return &regionv1.ValidatePostalCodeResponse{Valid: false, Errors: errs}, nil
	}

	locs := s.store.PostalCodes(req.GetPostalCode())
	if len(locs) == 0 {
		errs = append(errs, fieldErr("postal_code", "kode pos tidak ditemukan"))
		return &regionv1.ValidatePostalCodeResponse{Valid: false, Errors: errs}, nil
	}

	var matches []data.PostalCode
	for _, l := range locs {
		if matchFilter(req.GetProvinceCode(), l.ProvinceCode) &&
			matchFilter(req.GetRegencyCode(), l.RegencyCode) &&
			matchFilter(req.GetDistrictCode(), l.DistrictCode) {
			matches = append(matches, l)
		}
	}

	hasFilter := req.GetProvinceCode() != "" || req.GetRegencyCode() != "" || req.GetDistrictCode() != ""
	if hasFilter && len(matches) == 0 {
		errs = append(errs, fieldErr("location", "kode pos tidak cocok dengan provinsi/kabupaten/kecamatan yang diberikan"))
	}

	return &regionv1.ValidatePostalCodeResponse{
		Valid:   len(errs) == 0,
		Errors:  errs,
		Matches: toPostalCodes(matches),
	}, nil
}

// ---------- helpers ----------

// matchFilter: filter kosong selalu cocok.
func matchFilter(filter, value string) bool {
	return filter == "" || filter == value
}

func fieldErr(field, msg string) *regionv1.FieldError {
	return &regionv1.FieldError{Field: field, Message: msg}
}

func toProvince(p data.Province) *regionv1.Province {
	return &regionv1.Province{Code: p.Code, Name: p.Name}
}

func toRegency(r data.Regency) *regionv1.Regency {
	return &regionv1.Regency{Code: r.Code, Name: r.Name, ProvinceCode: r.ProvinceCode}
}

func toDistrict(d data.District) *regionv1.District {
	return &regionv1.District{Code: d.Code, Name: d.Name, RegencyCode: d.RegencyCode}
}

func toPostalCodes(in []data.PostalCode) []*regionv1.PostalCode {
	out := make([]*regionv1.PostalCode, 0, len(in))
	for _, p := range in {
		out = append(out, &regionv1.PostalCode{
			PostalCode:   p.PostalCode,
			ProvinceCode: p.ProvinceCode,
			RegencyCode:  p.RegencyCode,
			DistrictCode: p.DistrictCode,
		})
	}
	return out
}
