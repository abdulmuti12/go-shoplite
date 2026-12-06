package regions

import (
	"strings"
	"testing"
)

const regionFixture = `INSERT INTO wilayah (kode, nama)
VALUES
('32','Jawa Barat'),
('32.73','Kota Bandung');
INSERT INTO wilayah (kode, nama)
VALUES
('32.73.01','Sukasari'),
('32.73.01.1001','Suka''rasa'),
('32.73.01.1002','Gegerkalong'),
('32.73.01.1003','Isola');`

const postalFixture = `INSERT INTO wilayah_kodepos(kode,kodepos)
VALUES
('32.73.01.1001', '40152');
INSERT INTO wilayah_kodepos(kode,kodepos)
VALUES
('32.73.01.1002', '01234');`

func TestParseEmsifa(t *testing.T) {
	entries, err := ParseEmsifa(strings.NewReader(regionFixture), strings.NewReader(postalFixture))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 6 || entries[0].ParentID != 0 || entries[0].Level != Province {
		t.Fatalf("unexpected hierarchy: %+v", entries)
	}
	village := entries[3]
	if village.ID != 13273011001 || village.Code != "32.73.01.1001" || village.ParentID != entries[2].ID ||
		village.Level != Village || !village.Active || village.Name != "Suka'rasa" ||
		village.PostalCode == nil || *village.PostalCode != "40152" {
		t.Fatalf("unexpected village: %+v", village)
	}
	if entries[4].PostalCode == nil || *entries[4].PostalCode != "01234" || entries[5].PostalCode != nil {
		t.Fatal("leading zeros or missing postal mapping were not preserved")
	}
}

func TestParseEmsifaRejectsInconsistentDumps(t *testing.T) {
	for _, tc := range []struct{ name, regional, postal, message string }{
		{"orphan", strings.Replace(regionFixture, "32.73.01.1001", "32.73.02.1001", 1), postalFixture, "missing parent"},
		{"duplicate region", strings.Replace(regionFixture, "32.73.01.1002", "32.73.01.1001", 1), postalFixture, "duplicate region"},
		{"invalid region code", strings.Replace(regionFixture, "32.73.01.1001", "32.73.01.101", 1), postalFixture, "invalid region code"},
		{"truncated later insert", strings.TrimSuffix(regionFixture, ";") + ",", postalFixture, "incomplete"},
		{"postal for unknown village", regionFixture, strings.Replace(postalFixture, "32.73.01.1002", "32.73.01.1004", 1), "invalid village"},
		{"invalid postal code", regionFixture, strings.Replace(postalFixture, "40152", "4015X", 1), "invalid postal code"},
		{"duplicate postcode", regionFixture, strings.Replace(postalFixture, "32.73.01.1002", "32.73.01.1001", 1), "duplicate postal mapping"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseEmsifa(strings.NewReader(tc.regional), strings.NewReader(tc.postal))
			if err == nil || !strings.Contains(err.Error(), tc.message) {
				t.Fatalf("got %v, want an error containing %q", err, tc.message)
			}
		})
	}
}

func TestResolvePostalCode(t *testing.T) {
	for _, tc := range []struct {
		name, catalog, entered, want string
		invalid                      bool
	}{
		{"catalog fills blank", "01234", "", "01234", false},
		{"catalog matches", "40152", " 40152 ", "40152", false},
		{"catalog rejects mismatch", "40152", "40153", "", true},
		{"manual valid", "", "01234", "01234", false},
		{"manual placeholder", "", "00000", "", true},
		{"manual wrong length", "", "1234", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ResolvePostalCode(tc.catalog, tc.entered)
			if (err != nil) != tc.invalid || got != tc.want {
				t.Fatalf("got %q, %v; want %q and invalid=%v", got, err, tc.want, tc.invalid)
			}
		})
	}
}
