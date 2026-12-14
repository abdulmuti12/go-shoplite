package gormrepo

import (
	"context"
	"errors"
	"fmt"
	"github.com/theluxuryasia/api-backend-lap-go/internal/domain/entity"
	"github.com/theluxuryasia/api-backend-lap-go/internal/domain/ports"
	"gorm.io/gorm"
	"strings"
	"time"
)

var ErrNotFound = errors.New("record not found")

type Records struct {
	DB         *gorm.DB
	Columns    map[string]map[string]bool
	SearchCols map[string][]string
}

func NewRecords(db *gorm.DB) Records { return Records{DB: db, Columns: entity.AllowedColumns(), SearchCols: entity.SearchColumns()} }
func (r Records) check(table string) error {
	if _, ok := r.Columns[table]; !ok {
		return fmt.Errorf("unknown table %q", table)
	}
	return nil
}
func readTable(table string) string {
	if table == "transaction" {
		return "checkout_payments"
	}
	return table
}

func (r Records) List(ctx context.Context, q ports.Query) (ports.Page, error) {
	if e := r.check(q.Table); e != nil {
		return ports.Page{}, e
	}
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PerPage < 1 {
		q.PerPage = 10
	}
	if q.PerPage > 100 {
		q.PerPage = 100
	}
	tx := r.DB.WithContext(ctx).Table(readTable(q.Table))
	for k, v := range q.Filters {
		if !r.Columns[q.Table][k] {
			continue
		}
		if k == "status" && strings.EqualFold(v, "active") {
			tx = tx.Where("`"+k+"` = ?", v)
		} else {
			tx = tx.Where("`"+k+"` LIKE ?", "%"+v+"%")
		}
	}
	if q.Search != "" {
		if clause, args := searchClause(r.SearchCols, q.Table, q.Search); clause != "" {
			tx = tx.Where(clause, args...)
		}
	}
	// Date-range filter on created_at. `To` is inclusive of the whole day, so
	// we extend it to end-of-day (23:59:59) so a single-day filter still works.
	if r.Columns[q.Table]["created_at"] {
		if q.From != "" {
			tx = tx.Where("`created_at` >= ?", q.From+" 00:00:00")
		}
		if q.To != "" {
			tx = tx.Where("`created_at` <= ?", q.To+" 23:59:59")
		}
	}
	var count int64
	if e := tx.Count(&count).Error; e != nil {
		return ports.Page{}, e
	}
	rows := []map[string]any{}
	// q.Order is supplied by application only; never copy it from request query.
	order := "`id` DESC"
	if !r.Columns[q.Table]["id"] {
		order = "1"
	}
	if e := tx.Order(order).Limit(q.PerPage).Offset((q.Page - 1) * q.PerPage).Find(&rows).Error; e != nil {
		return ports.Page{}, e
	}
	for _, row := range rows {
		normalize(row)
	}
	return ports.Page{Rows: rows, Total: count, Page: q.Page, PerPage: q.PerPage}, nil
}
// searchClause builds "c1 LIKE ? OR c2 LIKE ? ..." with one bound arg per column.
// Column names come from the static allowlist; the search term is a bound param,
// so it can never break out of the SQL. Returns "" when the table has no
// searchable columns, leaving the query unfiltered.
func searchClause(cols map[string][]string, table, term string) (string, []any) {
	fields := cols[table]
	if len(fields) == 0 {
		return "", nil
	}
	args := make([]any, len(fields))
	var b strings.Builder
	for i, c := range fields {
		if i > 0 {
			b.WriteString(" OR ")
		}
		b.WriteString("`" + c + "` LIKE ?")
		args[i] = "%" + term + "%"
	}
	return b.String(), args
}

func (r Records) Find(ctx context.Context, table string, id any) (map[string]any, error) {
	if e := r.check(table); e != nil {
		return nil, e
	}
	row := map[string]any{}
	e := r.DB.WithContext(ctx).Table(readTable(table)).Where("id = ?", id).Take(&row).Error
	if errors.Is(e, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if e != nil {
		return nil, e
	}
	normalize(row)
	return row, nil
}
func (r Records) Create(ctx context.Context, table string, values map[string]any) (map[string]any, error) {
	if e := r.check(table); e != nil {
		return nil, e
	}
	if len(values) == 0 {
		return nil, errors.New("no writable fields")
	}
	if r.Columns[table]["created_at"] {
		values["created_at"] = time.Now()
	}
	if r.Columns[table]["updated_at"] {
		values["updated_at"] = time.Now()
	}
	err := r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if e := tx.Table(table).Create(&values).Error; e != nil {
			return e
		}
		// GORM map inserts do NOT backfill the primary key. Same connection via transaction.
		if r.Columns[table]["id"] && values["id"] == nil {
			var id uint64
			if e := tx.Raw("SELECT LAST_INSERT_ID()").Scan(&id).Error; e != nil {
				return e
			}
			values["id"] = id
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	normalize(values)
	return values, nil
}
func (r Records) Update(ctx context.Context, table string, id any, values map[string]any) (map[string]any, error) {
	if e := r.check(table); e != nil {
		return nil, e
	}
	if len(values) == 0 {
		return r.Find(ctx, table, id)
	}
	if r.Columns[table]["updated_at"] {
		values["updated_at"] = time.Now()
	}
	result := r.DB.WithContext(ctx).Table(table).Where("id = ?", id).Updates(values)
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 { // No-op updates have RowsAffected=0 in MySQL; check record existence.
		return r.Find(ctx, table, id)
	}
	return r.Find(ctx, table, id)
}
func (r Records) Delete(ctx context.Context, table string, id any) error {
	if e := r.check(table); e != nil {
		return e
	}
	result := r.DB.WithContext(ctx).Table(table).Where("id=?", id).Delete(&map[string]any{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
func (r Records) All(ctx context.Context, table string, filters map[string]any) ([]map[string]any, error) {
	if e := r.check(table); e != nil {
		return nil, e
	}
	q := r.DB.WithContext(ctx).Table(readTable(table))
	for k, v := range filters {
		if !r.Columns[table][k] {
			return nil, errors.New("invalid filter field")
		}
		q = q.Where("`"+k+"`=?", v)
	}
	rows := []map[string]any{}
	e := q.Limit(10000).Find(&rows).Error
	if e != nil {
		return nil, e
	}
	for _, x := range rows {
		normalize(x)
	}
	return rows, nil
}
func (r Records) Count(ctx context.Context, table string, filters map[string]any) (int64, error) {
	if e := r.check(table); e != nil {
		return 0, e
	}
	q := r.DB.WithContext(ctx).Table(readTable(table))
	for k, v := range filters {
		if !r.Columns[table][k] {
			return 0, errors.New("invalid filter field")
		}
		q = q.Where("`"+k+"`=?", v)
	}
	var count int64
	if e := q.Count(&count).Error; e != nil {
		return 0, e
	}
	return count, nil
}
func normalize(m map[string]any) {
	for k, v := range m {
		if b, ok := v.([]byte); ok {
			m[k] = string(b)
		}
	}
}
