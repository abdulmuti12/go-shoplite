package database

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"gorm.io/gorm"
	"os"
	"path/filepath"
	"strings"
)

// MigrateUp records checksums, runs only forward migrations, never auto-drops data.
// SQL migrations apply to EMPTY databases; never run against production without schema diff.
func MigrateUp(db *gorm.DB, dir string) error {
	if e := db.Exec("CREATE TABLE IF NOT EXISTS go_schema_migrations (name VARCHAR(255) NOT NULL PRIMARY KEY, checksum CHAR(64) NOT NULL, applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP) ENGINE=InnoDB").Error; e != nil {
		return e
	}
	paths, e := filepath.Glob(filepath.Join(dir, "*.up.sql"))
	if e != nil {
		return e
	}
	if len(paths) == 0 {
		return fmt.Errorf("no .up.sql files in %s", dir)
	}
	for _, p := range paths {
		content, e := os.ReadFile(p)
		if e != nil {
			return e
		}
		name := filepath.Base(p)
		hash := sha256.Sum256(content)
		sum := hex.EncodeToString(hash[:])
		var item struct{ Checksum string }
		e = db.Table("go_schema_migrations").Select("checksum").Where("name=?", name).Take(&item).Error
		if e == nil {
			if item.Checksum != sum {
				return fmt.Errorf("migration modified after apply: %s", name)
			}
			continue
		}
	// Strip all comment lines before splitting, so comments between
	// statements don't get executed as SQL.
	stripped := strings.ReplaceAll(string(content), "\r\n", "\n")
	lines := strings.Split(stripped, "\n")
	var kept []string
	for _, ln := range lines {
		if strings.HasPrefix(strings.TrimSpace(ln), "--") {
			continue
		}
		kept = append(kept, ln)
	}
	for _, sql := range strings.Split(strings.Join(kept, "\n"), ";") {
			stmt := strings.TrimSpace(sql)
			if stmt == "" {
				continue
			}
			if e := db.Exec(stmt).Error; e != nil {
				return fmt.Errorf("%s: %w", name, e)
			}
		}
		if e := db.Exec("INSERT INTO go_schema_migrations (name,checksum) VALUES (?,?)", name, sum).Error; e != nil {
			return e
		}
	}
	return nil
}
