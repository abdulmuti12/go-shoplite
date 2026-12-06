package regions

import (
	"context"
	"errors"
	"strconv"
	"strings"
)

// Imported IDs are above the signed INT range of the legacy master tables
// and below JavaScript's maximum safe integer.
const ImportedIDBase uint64 = 10_000_000_000

type Level uint8

const (
	Province Level = iota + 1
	City
	District
	Village
)

var ErrNotFound = errors.New("Pilihan wilayah tidak sesuai atau tidak tersedia.")

type Entry struct {
	ID         uint64
	Code       string
	ParentID   uint64
	Level      Level
	Name       string
	PostalCode *string
	Active     bool
}

type Selection struct {
	ProvinceID, CityID, DistrictID, VillageID uint64
}

func (s Selection) Imported() bool {
	return s.ProvinceID >= ImportedIDBase || s.CityID >= ImportedIDBase ||
		s.DistrictID >= ImportedIDBase || s.VillageID >= ImportedIDBase
}

type Address struct {
	Province, City, District, Village, PostalCode string
	PostalID                                      uint64
}

type Repository interface {
	List(context.Context, Level, uint64) ([]Entry, error)
	Resolve(context.Context, Selection) (Address, error)
}

func ValidPostalCode(s string) bool {
	if len(s) != 5 {
		return false
	}
	for i := range s {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return s != "00000"
}

// ResolvePostalCode uses the catalog code when available and accepts a
// customer-provided code for regions without a postal mapping.
func ResolvePostalCode(catalog, entered string) (string, error) {
	entered = strings.TrimSpace(entered)
	if ValidPostalCode(catalog) {
		if entered != "" && entered != catalog {
			return "", errors.New("Kode pos tidak sesuai dengan kelurahan atau desa yang dipilih.")
		}
		return catalog, nil
	}
	if !ValidPostalCode(entered) {
		return "", errors.New("Kode pos wajib diisi dengan 5 digit yang valid.")
	}
	return entered, nil
}

func codeEntry(code, name string) (Entry, error) {
	segments := strings.Split(code, ".")
	level := Level(len(segments))
	if len(segments) > int(Village) {
		return Entry{}, errors.New("invalid region level")
	}
	for i, segment := range segments {
		width := 2
		if i == 3 {
			width = 4
		}
		value, err := strconv.ParseUint(segment, 10, 64)
		if len(segment) != width || err != nil || value == 0 {
			return Entry{}, errors.New("invalid region code")
		}
	}
	joined := strings.Join(segments, "")
	number, _ := strconv.ParseUint(joined, 10, 64)
	entry := Entry{ID: ImportedIDBase + number, Code: code, Level: level, Name: name, Active: true}
	if level > Province {
		parent, _ := strconv.ParseUint(joined[:len(joined)-len(segments[len(segments)-1])], 10, 64)
		entry.ParentID = ImportedIDBase + parent
	}
	return entry, nil
}
