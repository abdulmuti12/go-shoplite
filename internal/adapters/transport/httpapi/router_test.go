package httpapi

import (
	"github.com/theluxuryasia/api-backend-lap-go/internal/application/catalog"
	"github.com/theluxuryasia/api-backend-lap-go/internal/application/identity"
	"github.com/theluxuryasia/api-backend-lap-go/internal/application/roles"
	"github.com/theluxuryasia/api-backend-lap-go/internal/platform/config"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestPathMatching(t *testing.T) {
	m, ok := match("/api/admins/logo/{id}/set-active", "/api/admins/logo/25/set-active")
	if !ok || m["id"] != "25" {
		t.Fatalf("parameter match failed: %v", m)
	}
	if _, ok := match("/api/admins/role/{id}", "/api/admins/role"); ok {
		t.Fatal("unexpected match")
	}
}
func TestCriticalRoutesRegistered(t *testing.T) {
	h := New(nil, catalog.Service{}, identity.Service{}, identity.ResetService{}, nil, roles.Service{}, config.Config{}, time.Minute)
	for _, want := range []Route{
		{Method: http.MethodPost, Pattern: "/api/admins/login"},
		{Method: http.MethodGet, Pattern: "/api/admins/me"},
		{Method: http.MethodGet, Pattern: "/api/admins/get-edit-role/{id}"},
		{Method: http.MethodPatch, Pattern: "/api/admins/logo/{id}/set-active"},
		{Method: http.MethodGet, Pattern: "/api/product/{id}"},
		{Method: http.MethodPost, Pattern: "/api/customers/register"},
		{Method: http.MethodGet, Pattern: "/api/customers/get-province"},
		{Method: http.MethodPost, Pattern: "/api/customers/create-address"},
		{Method: http.MethodPost, Pattern: "/api/customers/checkout"},
		{Method: http.MethodGet, Pattern: "/api/customers/checkout/{id}"},
		{Method: http.MethodPost, Pattern: "/api/admins/transaction/{id}/confirm-payment"},
	} {
		found := false
		for _, actual := range h.Routes {
			if actual.Method == want.Method && actual.Pattern == want.Pattern {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("missing %s %s", want.Method, want.Pattern)
		}
	}
}

func TestCustomerOrderHistoryRequiresAuthentication(t *testing.T) {
	h := New(nil, catalog.Service{}, identity.Service{}, identity.ResetService{}, nil, roles.Service{}, config.Config{}, time.Minute)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/customers/orders", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("GET /api/customers/orders without auth = %d, want 401", w.Code)
	}
}

func TestTransactionConfirmationRouteIsAdminOnly(t *testing.T) {
	h := New(nil, catalog.Service{}, identity.Service{}, identity.ResetService{}, nil, roles.Service{}, config.Config{}, time.Minute)
	for _, route := range h.Routes {
		if route.Method == http.MethodPost && route.Pattern == "/api/admins/transaction/{id}/confirm-payment" {
			if route.Auth != "admin" || route.Table != "transaction" || route.Action != "transaction-confirm-payment" {
				t.Fatalf("unsafe confirmation route: %#v", route)
			}
			return
		}
	}
	t.Fatal("transaction confirmation route not found")
}

// TestAdminEditRoutesCarryTable guards against the regression where the
// /api/admins/*-edit/{id} routes were registered with an empty Table field,
// which made crud.go look up CRUD.Definitions[""] and fail with
// "invalid field: table" (HTTP 500). Each route must carry the correct table
// name so the edit action queries the right resource.
func TestAdminEditRoutesCarryTable(t *testing.T) {
	h := New(nil, catalog.Service{}, identity.Service{}, identity.ResetService{}, nil, roles.Service{}, config.Config{}, time.Minute)
	wants := map[string]string{
		"/api/admins/adminEdit/{id}":         "admins",
		"/api/admins/banner-edit/{id}":       "banner",
		"/api/admins/made-edit/{id}":         "made",
		"/api/admins/brand-edit/{id}":        "brands",
		"/api/admins/edit-product/{id}":      "product",
		"/api/admins/edit-promotion/{id}":    "promotions",
		"/api/admins/edit-pressrelease/{id}": "press_releases",
		"/api/admins/edit-project/{id}":      "projects",
		"/api/admins/edit-catalog/{id}":      "catalogs",
		"/api/admins/logo-edit/{id}":         "logos",
	}
	for pattern, table := range wants {
		found := false
		for _, actual := range h.Routes {
			if actual.Method == http.MethodGet && actual.Pattern == pattern {
				found = true
				if actual.Table != table {
					t.Errorf("route %s has Table=%q, want %q", pattern, actual.Table, table)
				}
				if actual.Action != "edit" {
					t.Errorf("route %s has Action=%q, want %q", pattern, actual.Action, "edit")
				}
				break
			}
		}
		if !found {
			t.Errorf("route %s not found", pattern)
		}
	}
}
