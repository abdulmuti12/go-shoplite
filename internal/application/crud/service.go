package crud

import (
	"context"
	"errors"
	"fmt"
	"github.com/theluxuryasia/api-backend-lap-go/internal/domain/ports"
	"strings"
	"time"
)

var ErrInvalid = errors.New("invalid field")

type Definition struct {
	Table         string
	Fields        map[string]bool
	Readonly      map[string]bool
	DefaultFilter map[string]string
	Resource      string
}
type Service struct {
	Repo        ports.Records
	Definitions map[string]Definition
}

func (s *Service) Definition(table string) (Definition, error) {
	d, ok := s.Definitions[table]
	if !ok {
		return d, fmt.Errorf("%w: table", ErrInvalid)
	}
	return d, nil
}
func (s *Service) List(ctx context.Context, table string, filter map[string]string, search string, from, to string, page, size int) (ports.Page, error) {
	d, err := s.Definition(table)
	if err != nil {
		return ports.Page{}, err
	}
	// Only accept From/To that parse as a real YYYY-MM-DD date; drop malformed
	// values so they can't ever reach the SQL string as user input.
	if _, e := time.Parse("2006-01-02", from); e != nil {
		from = ""
	}
	if _, e := time.Parse("2006-01-02", to); e != nil {
		to = ""
	}
	f := map[string]string{}
	for k, v := range filter {
		if v != "" && d.Fields[k] {
			f[k] = v
		}
	}
	for k, v := range d.DefaultFilter {
		f[k] = v
	}
	return s.Repo.List(ctx, ports.Query{Table: table, Filters: f, Search: search, From: from, To: to, Page: page, PerPage: size, Order: "id DESC"})
}
func (s *Service) Find(ctx context.Context, table string, id any) (map[string]any, error) {
	if _, e := s.Definition(table); e != nil {
		return nil, e
	}
	return s.Repo.Find(ctx, table, id)
}
func (s *Service) Save(ctx context.Context, table string, id any, body map[string]any) (map[string]any, error) {
	d, e := s.Definition(table)
	if e != nil {
		return nil, e
	}
	safe := map[string]any{}
	for k, v := range body {
		if !d.Fields[k] || d.Readonly[k] || strings.ContainsAny(k, " .`;") {
			continue
		}
		safe[k] = v
	}
	if id == nil {
		return s.Repo.Create(ctx, table, safe)
	}
	return s.Repo.Update(ctx, table, id, safe)
}
func (s *Service) Delete(ctx context.Context, table string, id any) error {
	if _, e := s.Definition(table); e != nil {
		return e
	}
	return s.Repo.Delete(ctx, table, id)
}
func (s *Service) Count(ctx context.Context, table string, filters map[string]any) (int64, error) {
	if _, e := s.Definition(table); e != nil {
		return 0, e
	}
	return s.Repo.Count(ctx, table, filters)
}
