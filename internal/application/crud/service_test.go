package crud

import (
	"context"
	"testing"

	"github.com/theluxuryasia/api-backend-lap-go/internal/domain/ports"
)

// fakeRecords implements ports.Records with in-memory state so Save() can be
// tested without a database: it records the exact map passed to Create/Update
// so tests can assert which fields survived the allowlist filter.
type fakeRecords struct {
	lastCreateValues map[string]any
	lastUpdateID     any
	lastUpdateValues map[string]any
}

func (f *fakeRecords) List(ctx context.Context, q ports.Query) (ports.Page, error) {
	return ports.Page{}, nil
}
func (f *fakeRecords) Find(ctx context.Context, table string, id any) (map[string]any, error) {
	return nil, nil
}
func (f *fakeRecords) Create(ctx context.Context, table string, values map[string]any) (map[string]any, error) {
	f.lastCreateValues = values
	return values, nil
}
func (f *fakeRecords) Update(ctx context.Context, table string, id any, values map[string]any) (map[string]any, error) {
	f.lastUpdateID = id
	f.lastUpdateValues = values
	return values, nil
}
func (f *fakeRecords) Delete(ctx context.Context, table string, id any) error { return nil }
func (f *fakeRecords) All(ctx context.Context, table string, filters map[string]any) ([]map[string]any, error) {
	return nil, nil
}
func (f *fakeRecords) Count(ctx context.Context, table string, filters map[string]any) (int64, error) {
	return 0, nil
}

// TestSaveForwardsStockForProduct verifies the product-stock migration's
// allowlist entry end-to-end at the application layer: "stock" must reach
// the repository untouched, while readonly/malformed fields must be dropped.
func TestSaveForwardsStockForProduct(t *testing.T) {
	fake := &fakeRecords{}
	svc := &Service{
		Repo: fake,
		Definitions: map[string]Definition{
			"product": {
				Table:    "product",
				Fields:   map[string]bool{"id": true, "name": true, "stock": true, "stock_type": true},
				Readonly: map[string]bool{"created_at": true, "updated_at": true},
			},
		},
	}

	// Create path (id == nil)
	createBody := map[string]any{
		"name":       "Test Product",
		"stock":      42,
		"stock_type": "ready",
		"created_at": "2000-01-01", // readonly, must be dropped
		"evil;drop":  "x",          // malformed key, must be dropped
	}
	if _, err := svc.Save(context.Background(), "product", nil, createBody); err != nil {
		t.Fatalf("Save(create) returned error: %v", err)
	}
	if got := fake.lastCreateValues["stock"]; got != 42 {
		t.Errorf("stock not forwarded on create, got: %#v", got)
	}
	if _, leaked := fake.lastCreateValues["created_at"]; leaked {
		t.Error("readonly field created_at was not dropped")
	}
	if _, leaked := fake.lastCreateValues["evil;drop"]; leaked {
		t.Error("malformed field key was not dropped")
	}

	// Update path (id != nil)
	fake2 := &fakeRecords{}
	svc2 := &Service{
		Repo: fake2,
		Definitions: map[string]Definition{
			"product": {
				Table:    "product",
				Fields:   map[string]bool{"id": true, "name": true, "stock": true, "stock_type": true},
				Readonly: map[string]bool{"created_at": true, "updated_at": true},
			},
		},
	}
	if _, err := svc2.Save(context.Background(), "product", 1001, map[string]any{"stock": 7}); err != nil {
		t.Fatalf("Save(update) returned error: %v", err)
	}
	if fake2.lastUpdateID != 1001 {
		t.Errorf("unexpected update id: %#v", fake2.lastUpdateID)
	}
	if got := fake2.lastUpdateValues["stock"]; got != 7 {
		t.Errorf("stock not forwarded on update, got: %#v", got)
	}
}
