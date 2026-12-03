package entity

import (
	"testing"
)

// TestProductAllowsStockColumn guards the allowlist entry added by the
// product-stock migration (0002_product_stock). If this test starts failing,
// the "stock" field was removed from AllowedColumns and CRUD create/update
// will silently drop it from persisted data.
func TestProductAllowsStockColumn(t *testing.T) {
	allowed := AllowedColumns()["product"]
	if allowed == nil {
		t.Fatal("product table missing from AllowedColumns")
	}
	if !allowed["stock"] {
		t.Fatal(`"stock" is not in the product allowlist`)
	}
	// stock_type (pre-existing, different field) must remain untouched too,
	// so we don't accidentally shadow it while adding stock.
	if !allowed["stock_type"] {
		t.Error(`"stock_type" unexpectedly missing from product allowlist`)
	}
}
