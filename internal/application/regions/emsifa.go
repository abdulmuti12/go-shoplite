package regions

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode/utf8"
)

// These dumps are the source inputs named in Emsifa's v2 publish workflow.
const (
	EmsifaRegionSource = "https://raw.githubusercontent.com/cahyadsn/wilayah/refs/heads/master/db/wilayah.sql"
	EmsifaPostalSource = "https://raw.githubusercontent.com/cahyadsn/wilayah_kodepos/refs/heads/main/db/wilayah_kodepos.sql"
)

var tuple = regexp.MustCompile(`^\('([0-9.]+)'\s*,\s*'((?:[^'\\]|''|\\['\\])*)'\)\s*([,;])$`)
var unescapeSQL = strings.NewReplacer("''", "'", "\\'", "'", "\\\\", "\\")

// ParseEmsifa extracts the two data INSERTs from the upstream dumps without
// executing SQL. It validates the complete hierarchy before it can be imported.
func ParseEmsifa(regionDump, postalDump io.Reader) ([]Entry, error) {
	entries := make([]Entry, 0, 100000)
	byCode := make(map[string]int)
	var counts [5]int
	err := readTuples(regionDump, "wilayah", func(code, name string) error {
		name = strings.TrimSpace(name)
		if name == "" || !utf8.ValidString(name) || utf8.RuneCountInString(name) > 255 {
			return fmt.Errorf("invalid name for %s", code)
		}
		if _, exists := byCode[code]; exists {
			return fmt.Errorf("duplicate region %s", code)
		}
		entry, err := codeEntry(code, name)
		if err != nil {
			return fmt.Errorf("region %s: %w", code, err)
		}
		byCode[code] = len(entries)
		entries = append(entries, entry)
		counts[entry.Level]++
		return nil
	})
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if entry.Level > Province {
			parent := entry.Code[:strings.LastIndexByte(entry.Code, '.')]
			if _, ok := byCode[parent]; !ok {
				return nil, fmt.Errorf("missing parent %s for %s", parent, entry.Code)
			}
		}
	}
	for level := Province; level <= Village; level++ {
		if counts[level] == 0 {
			return nil, fmt.Errorf("missing regions at level %d", level)
		}
	}

	err = readTuples(postalDump, "wilayah_kodepos", func(code, postal string) error {
		index, ok := byCode[code]
		if !ok || entries[index].Level != Village {
			return fmt.Errorf("postal code refers to invalid village %s", code)
		}
		if !ValidPostalCode(postal) {
			return fmt.Errorf("invalid postal code for %s", code)
		}
		if entries[index].PostalCode != nil {
			return fmt.Errorf("duplicate postal mapping for %s", code)
		}
		entries[index].PostalCode = &postal
		return nil
	})
	if err != nil {
		return nil, err
	}
	return entries, nil
}

func readTuples(input io.Reader, table string, accept func(string, string) error) error {
	scanner := bufio.NewScanner(input)
	prefix := "INSERT INTO " + table
	inInsert := false
	complete := false
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text())
		if !inInsert {
			if strings.HasPrefix(line, prefix) {
				rest := strings.TrimSpace(strings.TrimPrefix(line, prefix))
				inInsert = strings.HasPrefix(rest, "(")
			}
			continue
		}
		if line == "VALUES" || line == "" {
			continue
		}
		match := tuple.FindStringSubmatch(line)
		if len(match) == 0 {
			return fmt.Errorf("%s line %d: unexpected data tuple", table, lineNumber)
		}
		if err := accept(match[1], unescapeSQL.Replace(match[2])); err != nil {
			return fmt.Errorf("%s line %d: %w", table, lineNumber, err)
		}
		if match[3] == ";" {
			inInsert = false
			complete = true
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	if inInsert || !complete {
		return fmt.Errorf("%s: incomplete or missing data INSERT", table)
	}
	return nil
}
