package httpapi

import (
	"github.com/theluxuryasia/api-backend-lap-go/internal/application/catalog"
	"github.com/theluxuryasia/api-backend-lap-go/internal/application/identity"
	"github.com/theluxuryasia/api-backend-lap-go/internal/application/roles"
	"github.com/theluxuryasia/api-backend-lap-go/internal/platform/config"
	"net/http"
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
