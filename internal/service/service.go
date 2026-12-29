// Package service berisi logika bisnis data wilayah: pencarian dan validasi.
// Tidak bergantung pada HTTP, sehingga bisa dipakai ulang.
package service

import (
	"errors"
	"regexp"

	"indonesia-regions-api/internal/data"
)

var (
	// ErrNotFound: data yang diminta tidak ada.
	ErrNotFound = errors.New("not found")
	// ErrInvalid: input tidak valid (misalnya kode kosong atau format salah).
	ErrInvalid = errors.New("invalid input")
)

var postalCodeRe = regexp.MustCompile(`^\d{5}$`)

// FieldError menjelaskan satu kesalahan validasi pada sebuah field.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// RegionCheck adalah input validasi hierarki wilayah. Kabupaten dan kecamatan opsional.
type RegionCheck struct {
	ProvinceCode string `json:"province_code"`
	RegencyCode  string `json:"regency_code"`
	DistrictCode string `json:"district_code"`
}

// PostalCheck adalah input validasi kode pos dengan filter wilayah opsional.
type PostalCheck struct {
	PostalCode   string `json:"postal_code"`
	ProvinceCode string `json:"province_code"`
	RegencyCode  string `json:"regency_code"`
	DistrictCode string `json:"district_code"`
}

// ValidationResult: hasil validasi. Valid=false bukan error; alasannya ada di Errors.
type ValidationResult struct {
	Valid   bool              `json:"valid"`
	Errors  []FieldError      `json:"errors"`
	Matches []data.PostalCode `json:"matches,omitempty"`
}

type Service struct {
	store *data.Store
}

func New(store *data.Store) *Service {
	return &Service{store: store}
}

// ---------- Get ----------

func (s *Service) Province(code string) (data.Province, error) {
	if code == "" {
		return data.Province{}, ErrInvalid
	}
	p, ok := s.store.Province(code)
	if !ok {
		return data.Province{}, ErrNotFound
	}
	return p, nil
}

func (s *Service) Regency(code string) (data.Regency, error) {
	if code == "" {
		return data.Regency{}, ErrInvalid
	}
	r, ok := s.store.Regency(code)
	if !ok {
		return data.Regency{}, ErrNotFound
	}
	return r, nil
}

func (s *Service) District(code string) (data.District, error) {
	if code == "" {
		return data.District{}, ErrInvalid
	}
	d, ok := s.store.District(code)
	if !ok {
		return data.District{}, ErrNotFound
	}
	return d, nil
}

// PostalCodeLocations mengembalikan semua lokasi untuk satu kode pos.
func (s *Service) PostalCodeLocations(postalCode string) ([]data.PostalCode, error) {
	if !postalCodeRe.MatchString(postalCode) {
		return nil, ErrInvalid
	}
	locs := s.store.PostalCodes(postalCode)
	if len(locs) == 0 {
		return nil, ErrNotFound
	}
	return locs, nil
}

// ---------- List ----------

func (s *Service) Provinces() []data.Province {
	return s.store.Provinces()
}

// Regencies: provinceCode kosong = semua. Provinsi yang diisi tapi tidak ada -> ErrNotFound.
func (s *Service) Regencies(provinceCode string) ([]data.Regency, error) {
	if provinceCode != "" {
		if _, ok := s.store.Province(provinceCode); !ok {
			return nil, ErrNotFound
		}
	}
	return s.store.Regencies(provinceCode), nil
}

// Districts: regencyCode kosong = semua. Kabupaten yang diisi tapi tidak ada -> ErrNotFound.
func (s *Service) Districts(regencyCode string) ([]data.District, error) {
	if regencyCode != "" {
		if _, ok := s.store.Regency(regencyCode); !ok {
			return nil, ErrNotFound
		}
	}
	return s.store.Districts(regencyCode), nil
}

// ---------- Validate ----------

// ValidateRegion memeriksa hierarki provinsi → kabupaten/kota → kecamatan.
func (s *Service) ValidateRegion(in RegionCheck) ValidationResult {
	var errs []FieldError
	pc, rc, dc := in.ProvinceCode, in.RegencyCode, in.DistrictCode

	if pc == "" {
		errs = append(errs, FieldError{"province_code", "wajib diisi"})
	} else if _, ok := s.store.Province(pc); !ok {
		errs = append(errs, FieldError{"province_code", "provinsi tidak ditemukan"})
	}

	if rc != "" {
		reg, ok := s.store.Regency(rc)
		switch {
		case !ok:
			errs = append(errs, FieldError{"regency_code", "kabupaten/kota tidak ditemukan"})
		case pc != "" && reg.ProvinceCode != pc:
			errs = append(errs, FieldError{"regency_code", "kabupaten/kota tidak berada di provinsi tersebut"})
		}
	}

	if dc != "" {
		dist, ok := s.store.District(dc)
		switch {
		case !ok:
			errs = append(errs, FieldError{"district_code", "kecamatan tidak ditemukan"})
		case rc != "" && dist.RegencyCode != rc:
			errs = append(errs, FieldError{"district_code", "kecamatan tidak berada di kabupaten/kota tersebut"})
		case rc == "" && pc != "":
			if reg, ok := s.store.Regency(dist.RegencyCode); ok && reg.ProvinceCode != pc {
				errs = append(errs, FieldError{"district_code", "kecamatan tidak berada di provinsi tersebut"})
			}
		}
	}

	return ValidationResult{Valid: len(errs) == 0, Errors: nonNil(errs)}
}

// ValidatePostalCode memeriksa format, keberadaan, dan kecocokan kode pos dengan filter wilayah.
func (s *Service) ValidatePostalCode(in PostalCheck) ValidationResult {
	if !postalCodeRe.MatchString(in.PostalCode) {
		return ValidationResult{Errors: []FieldError{{"postal_code", "harus 5 digit angka"}}}
	}

	locs := s.store.PostalCodes(in.PostalCode)
	if len(locs) == 0 {
		return ValidationResult{Errors: []FieldError{{"postal_code", "kode pos tidak ditemukan"}}}
	}

	var matches []data.PostalCode
	for _, l := range locs {
		if matchFilter(in.ProvinceCode, l.ProvinceCode) &&
			matchFilter(in.RegencyCode, l.RegencyCode) &&
			matchFilter(in.DistrictCode, l.DistrictCode) {
			matches = append(matches, l)
		}
	}

	hasFilter := in.ProvinceCode != "" || in.RegencyCode != "" || in.DistrictCode != ""
	var errs []FieldError
	if hasFilter && len(matches) == 0 {
		errs = append(errs, FieldError{"location", "kode pos tidak cocok dengan provinsi/kabupaten/kecamatan yang diberikan"})
	}
	if matches == nil {
		matches = []data.PostalCode{}
	}
	return ValidationResult{Valid: len(errs) == 0, Errors: nonNil(errs), Matches: matches}
}

// matchFilter: filter kosong selalu cocok.
func matchFilter(filter, value string) bool {
	return filter == "" || filter == value
}

func nonNil(e []FieldError) []FieldError {
	if e == nil {
		return []FieldError{}
	}
	return e
}
