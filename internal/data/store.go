// Package data memuat data wilayah Indonesia dari file JSON yang di-embed
// ke dalam binary, lalu menyimpannya dalam index memori untuk pencarian cepat.
package data

import (
	"embed"
	"encoding/json"
	"fmt"
	"sort"
)

//go:embed json/*.json
var files embed.FS

const (
	provinceFile   = "json/province.json"
	regencyFile    = "json/regency.json"
	districtFile   = "json/district.json"
	postalCodeFile = "json/postal_code.json"
)

// Model data (tag json mengikuti format file sumber).

type Province struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type Regency struct {
	Code         string `json:"code"`
	Name         string `json:"name"`
	ProvinceCode string `json:"province_code"`
}

type District struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	RegencyCode string `json:"regency_code"`
}

type PostalCode struct {
	PostalCode   string `json:"postal_code"`
	ProvinceCode string `json:"province_code"`
	RegencyCode  string `json:"regency_code"`
	DistrictCode string `json:"district_code"`
}

// Store adalah index read-only; aman dipakai secara concurrent setelah Load.
type Store struct {
	provinces []Province
	regencies []Regency
	districts []District

	provinceByCode map[string]Province
	regencyByCode  map[string]Regency
	districtByCode map[string]District

	regenciesByProvince map[string][]Regency
	districtsByRegency  map[string][]District
	postalByCode        map[string][]PostalCode
}

// Load membaca seluruh file JSON yang di-embed dan membangun index.
func Load() (*Store, error) {
	var provinces []Province
	var regencies []Regency
	var districts []District
	var postals []PostalCode

	if err := readJSON(provinceFile, &provinces); err != nil {
		return nil, err
	}
	if err := readJSON(regencyFile, &regencies); err != nil {
		return nil, err
	}
	if err := readJSON(districtFile, &districts); err != nil {
		return nil, err
	}
	if err := readJSON(postalCodeFile, &postals); err != nil {
		return nil, err
	}

	s := &Store{
		provinces:           provinces,
		regencies:           regencies,
		districts:           districts,
		provinceByCode:      make(map[string]Province, len(provinces)),
		regencyByCode:       make(map[string]Regency, len(regencies)),
		districtByCode:      make(map[string]District, len(districts)),
		regenciesByProvince: make(map[string][]Regency),
		districtsByRegency:  make(map[string][]District),
		postalByCode:        make(map[string][]PostalCode),
	}

	for _, p := range provinces {
		s.provinceByCode[p.Code] = p
	}
	for _, r := range regencies {
		s.regencyByCode[r.Code] = r
		s.regenciesByProvince[r.ProvinceCode] = append(s.regenciesByProvince[r.ProvinceCode], r)
	}
	for _, d := range districts {
		s.districtByCode[d.Code] = d
		s.districtsByRegency[d.RegencyCode] = append(s.districtsByRegency[d.RegencyCode], d)
	}
	for _, p := range postals {
		s.postalByCode[p.PostalCode] = append(s.postalByCode[p.PostalCode], p)
	}

	return s, nil
}

func readJSON(name string, v any) error {
	b, err := files.ReadFile(name)
	if err != nil {
		return fmt.Errorf("baca %s: %w", name, err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		return fmt.Errorf("parse %s: %w", name, err)
	}
	return nil
}

// Provinces mengembalikan semua provinsi (urut kode).
func (s *Store) Provinces() []Province {
	out := make([]Province, len(s.provinces))
	copy(out, s.provinces)
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out
}

func (s *Store) Province(code string) (Province, bool) {
	p, ok := s.provinceByCode[code]
	return p, ok
}

func (s *Store) Regency(code string) (Regency, bool) {
	r, ok := s.regencyByCode[code]
	return r, ok
}

func (s *Store) District(code string) (District, bool) {
	d, ok := s.districtByCode[code]
	return d, ok
}

// Regencies mengembalikan kabupaten/kota. provinceCode kosong = semua.
func (s *Store) Regencies(provinceCode string) []Regency {
	if provinceCode == "" {
		out := make([]Regency, len(s.regencies))
		copy(out, s.regencies)
		return out
	}
	return append([]Regency(nil), s.regenciesByProvince[provinceCode]...)
}

// Districts mengembalikan kecamatan. regencyCode kosong = semua.
func (s *Store) Districts(regencyCode string) []District {
	if regencyCode == "" {
		out := make([]District, len(s.districts))
		copy(out, s.districts)
		return out
	}
	return append([]District(nil), s.districtsByRegency[regencyCode]...)
}

// PostalCodes mengembalikan semua lokasi untuk sebuah kode pos.
func (s *Store) PostalCodes(postalCode string) []PostalCode {
	return append([]PostalCode(nil), s.postalByCode[postalCode]...)
}
