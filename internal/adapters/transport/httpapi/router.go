package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/theluxuryasia/api-backend-lap-go/internal/application/catalog"
	"github.com/theluxuryasia/api-backend-lap-go/internal/application/checkout"
	"github.com/theluxuryasia/api-backend-lap-go/internal/application/crud"
	"github.com/theluxuryasia/api-backend-lap-go/internal/application/identity"
	"github.com/theluxuryasia/api-backend-lap-go/internal/application/regions"
	"github.com/theluxuryasia/api-backend-lap-go/internal/application/roles"
	"github.com/theluxuryasia/api-backend-lap-go/internal/domain/entity"
	"github.com/theluxuryasia/api-backend-lap-go/internal/domain/ports"
	"github.com/theluxuryasia/api-backend-lap-go/internal/platform/cache"
	"github.com/theluxuryasia/api-backend-lap-go/internal/platform/config"
	"github.com/theluxuryasia/api-backend-lap-go/internal/platform/storage"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

type Route struct{ Method, Pattern, Table, Action, Auth string }
type Handler struct {
	CRUD      *crud.Service
	Catalog   catalog.Service
	Checkout  checkout.Repository
	Payments  checkout.PaymentConfirmer
	Lifecycle checkout.LifecycleRepository
	Identity  identity.Service
	Regions   regions.Repository
	Addresses ports.CustomerAddressWriter
	Reset     identity.ResetService
	Content   ports.Content
	Roles     roles.Service
	Config    config.Config
	Upload    storage.Files
	Routes    []Route
	byMethod  map[string][]Route // pre-indexed router: O(matched-method routes), not O(all routes)
	Cache     *cache.Cache
}

func New(c *crud.Service, cat catalog.Service, i identity.Service, reset identity.ResetService, content ports.Content, roles roles.Service, cfg config.Config, ttl time.Duration) *Handler {
	h := &Handler{CRUD: c, Catalog: cat, Identity: i, Reset: reset, Content: content, Roles: roles, Config: cfg, Upload: storage.Files{Dir: cfg.UploadDir}, Cache: cache.New(ttl), byMethod: map[string][]Route{}}
	h.register()
	h.buildIndex()
	return h
}

// buildIndex groups routes by HTTP method so each request only scans its
// method's slice instead of the entire route table.
func (h *Handler) buildIndex() {
	h.byMethod = map[string][]Route{}
	for _, r := range h.Routes {
		h.byMethod[r.Method] = append(h.byMethod[r.Method], r)
	}
}
func (h *Handler) add(method, path, table, action, auth string) {
	h.Routes = append(h.Routes, Route{method, path, table, action, auth})
}
func (h *Handler) resource(path, table, auth string, readonly bool) {
	h.add("GET", path, table, "index", auth)
	if !readonly {
		h.add("POST", path, table, "store", auth)
	}
	h.add("GET", path+"/{id}", table, "show", auth)
	if !readonly {
		h.add("PUT", path+"/{id}", table, "update", auth)
		h.add("PATCH", path+"/{id}", table, "update", auth)
		h.add("DELETE", path+"/{id}", table, "destroy", auth)
	}
}
func (h *Handler) register() {
	h.add("GET", "/api/check-route", "", "ok", "")
	h.add("GET", "/api/admins/check-route", "", "ok", "")
	for _, r := range []struct{ method, path, table, action, auth string }{
		{"POST", "login", "", "admin-login", ""}, {"POST", "forgot_password", "", "forgot-password", ""}, {"POST", "reset_password", "", "reset-password", ""},
		{"GET", "active-logo", "", "active-logo", ""}, {"GET", "me", "", "admin-me", "admin"},
		{"POST", "change-password", "", "change-password", "admin"}, {"POST", "logout", "", "logout", "admin"},
		{"GET", "get-role", "", "get-role", "admin"}, {"GET", "get-menu", "", "get-menu", "admin"},
		{"GET", "get-edit-role/{id}", "", "role-edit", "admin"}, {"GET", "adminEdit/{id}", "admins", "edit", "admin"},
		{"GET", "banner-edit/{id}", "banner", "edit", "admin"}, {"GET", "made-edit/{id}", "made", "edit", "admin"},
		{"GET", "brand-edit/{id}", "brands", "edit", "admin"}, {"GET", "edit-product/{id}", "product", "edit", "admin"},
		{"GET", "edit-promotion/{id}", "promotions", "edit", "admin"}, {"GET", "edit-pressrelease/{id}", "press_releases", "edit", "admin"},
		{"GET", "edit-project/{id}", "projects", "edit", "admin"}, {"GET", "edit-catalog/{id}", "catalogs", "edit", "admin"},
		{"GET", "logo-edit/{id}", "logos", "edit", "admin"}, {"GET", "get-category", "", "get-category", "admin"},
		{"GET", "get-brand", "", "get-brand", "admin"}, {"GET", "get-material", "", "get-material", "admin"},
		{"GET", "dashboard", "", "dashboard", "admin"}, {"GET", "users", "", "users", "admin"},
		{"GET", "settings", "", "settings", "admin"}, {"PATCH", "logo/{id}/set-active", "", "logo-set-active", "admin"},
	} {
		h.add(r.method, "/api/admins/"+r.path, r.table, r.action, r.auth)
	}
	h.add("POST", "/api/admins/transaction/{id}/confirm-payment", "transaction", "transaction-confirm-payment", "admin")
	h.add("POST", "/api/admins/transaction/{id}/fulfillment/{operation}", "", "transaction-fulfillment", "admin")
	for _, x := range []struct {
		path, table string
		ro          bool
	}{
		{"admin", "admins", false}, {"role", "roles", false}, {"product", "product", false},
		{"promotion", "promotions", false}, {"press-release", "press_releases", false}, {"project", "projects", false},
		{"catalog", "catalogs", false}, {"banner", "banner", false}, {"contact-us", "contact_us", true},
		{"list-contact", "contact_us", true}, {"customer", "customers", true},
		{"order", "order", true}, {"made", "made", false}, {"transaction", "transaction", true},
		{"brand", "brands", false}, {"category", "category", false}, {"logo", "logos", false},
	} {
		h.resource("/api/admins/"+x.path, x.table, "admin", x.ro)
	}
	// Public Laravel apiResource routes; original controllers only implement certain methods.
	for _, x := range []struct {
		path, table string
		ro          bool
	}{
		{"product", "product", true}, {"project", "projects", true}, {"press", "press_releases", true},
	} {
		h.resource("/api/"+x.path, x.table, "", x.ro)
	}
	for _, x := range []struct{ path, action string }{
		{"part-color", "part-color"}, {"part-category", "get-category"}, {"part-type-product", "part-type"},
		{"part-brand", "get-brand"}, {"home-banner", "home-banner"},
		{"customer-promotion", "customer-promotion"}, {"press-release", "press-release"},
	} {
		h.add("GET", "/api/"+x.path, "", x.action, "")
	}
	h.add("POST", "/api/contact-us", "contact_us", "store", "")
	h.add("POST", "/api/email-subscriber", "email_subscribers", "subscribe", "")
	h.add("DELETE", "/api/admins/contact-us/{id}", "contact_us", "destroy", "admin")
	h.add("DELETE", "/api/admins/list-contact/{id}", "contact_us", "destroy", "admin")
	h.add("GET", "/api/customers/check-route", "", "ok", "")
	for _, x := range []struct{ method, path, action string }{
		{"POST", "register", "register"}, {"POST", "login-customer", "customer-login"},
		{"POST", "social-register-auth", "social-register"}, {"POST", "social-login", "social-login"},
	} {
		h.add(x.method, "/api/customers/"+x.path, "", x.action, "")
	}
	for _, x := range []struct{ method, path, action string }{
		{"GET", "me", "customer-me"}, {"POST", "logout", "logout"},
		{"POST", "change-password", "change-password"},
		{"GET", "get-province", "get-province"}, {"POST", "get-city", "get-city"},
		{"POST", "get-districts", "get-districts"}, {"POST", "get-subdistrict", "get-subdistrict"},
		{"POST", "get-postal-code", "get-postal-code"}, {"POST", "create-address", "create-address"},
		{"GET", "get-addresses", "get-addresses"}, {"POST", "update-address", "update-address"}, {"POST", "delete-address", "delete-address"},
		{"POST", "checkout", "checkout"}, {"GET", "checkout/{id}", "checkout-receipt"},
		{"GET", "orders", "checkout-history"},
		{"POST", "checkout/{id}/cancel", "checkout-cancel"},
		{"GET", "project/list", "project-list"}, {"GET", "contact_us/{id}", "contact-legacy"},
	} {
		h.add(x.method, "/api/customers/"+x.path, "", x.action, "customer")
	}
	// Laravel registered some public GET customer project/product under /customers without JWT.
	for _, x := range []struct {
		path, table, auth string
		ro                bool
	}{
		{"project", "projects", "", true},
		{"product", "product", "", true},
	} {
		h.resource("/api/customers/"+x.path, x.table, x.auth, x.ro)
	}
	h.add("POST", "/api/customers/contact-us", "contact_us", "store", "")
	h.add("GET", "/api/customers/customer-data/{id}", "customers", "show", "customer")
	h.add("POST", "/api/customers/email-subscriber", "email_subscribers", "subscribe", "")
}
func match(pattern, path string) (map[string]string, bool) {
	p := strings.Split(strings.Trim(pattern, "/"), "/")
	s := strings.Split(strings.Trim(path, "/"), "/")
	if len(p) != len(s) {
		return nil, false
	}
	args := map[string]string{}
	for k, v := range p {
		if strings.HasPrefix(v, "{") && strings.HasSuffix(v, "}") {
			if s[k] == "" {
				return nil, false
			}
			args[strings.Trim(v, "{}")] = s[k]
		} else if v != s[k] {
			return nil, false
		}
	}
	return args, true
}

type contextKey string

const actorKey contextKey = "actor"

type Actor struct {
	ID   uint64
	Kind string
}

func ActorFrom(ctx context.Context) Actor { a, _ := ctx.Value(actorKey).(Actor); return a }
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	origin := r.Header.Get("Origin")
	for _, a := range strings.Split(os.Getenv("CORS_ALLOWED_ORIGINS"), ",") {
		a = strings.TrimSpace(a)
		if origin != "" && a != "" && origin == a {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Accept")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			break
		}
	}
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	defer func() {
		if x := recover(); x != nil {
			log.Printf("request panic: %v", x)
			writeErr(w, 500, "Server Error", "Internal server error")
		}
	}()
	if strings.HasPrefix(r.URL.Path, "/storage/") {
		http.StripPrefix("/storage/", http.FileServer(http.Dir(h.Config.UploadDir))).ServeHTTP(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	r.Body = http.MaxBytesReader(w, r.Body, 76<<20)
	path := strings.TrimSuffix(r.URL.Path, "/")
	if path == "" {
		path = "/"
	}
	if r.URL.Path == "/healthz" || r.URL.Path == "/health" {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
		return
	}
	for _, route := range h.byMethod[r.Method] {
		args, ok := match(route.Pattern, path)
		if !ok {
			continue
		}
		if route.Auth != "" {
			raw := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
			if raw == "" || raw == r.Header.Get("Authorization") {
				writeErr(w, 401, "Unauthorized", "Token diperlukan")
				return
			}
			id, _, e := h.Identity.Authenticate(r.Context(), route.Auth, raw)
			if e != nil {
				writeErr(w, 401, "Unauthorized", "Token invalid atau expired")
				return
			}
			r = r.WithContext(context.WithValue(r.Context(), actorKey, Actor{ID: id, Kind: route.Auth}))
		}
		if route.Action == "index" || route.Action == "show" || route.Action == "edit" || route.Action == "store" || route.Action == "update" || route.Action == "destroy" {
			h.crud(w, r, route, args)
			return
		}
		h.special(w, r, route, args)
		return
	}
	// 404: no route of this method matched the path.
	writeErr(w, http.StatusNotFound, "Not Found", "Route not found")
}
func jsonOut(w http.ResponseWriter, status int, body any) {
	w.WriteHeader(status)
	if e := json.NewEncoder(w).Encode(body); e != nil {
		log.Printf("write JSON: %v", e)
	}
}
func success(w http.ResponseWriter, data any, msg string) {
	jsonOut(w, 200, map[string]any{"success": true, "message": msg, "data": data, "status": 200})
}

// Laravel BaseController typically forces HTTP 401 and status:401 regardless of supplied status.
// Real validation / duplicate custom actions use 422 / 409 as in Laravel request rules.
func writeErr(w http.ResponseWriter, status int, err, detail string) {
	jsonOut(w, status, map[string]any{"success": false, "message": detail, "error": err, "status": status})
}
func parseJSON(r *http.Request) (map[string]any, error) {
	ctype := r.Header.Get("Content-Type")
	if strings.HasPrefix(ctype, "multipart/form-data") || strings.HasPrefix(ctype, "application/x-www-form-urlencoded") {
		if strings.HasPrefix(ctype, "multipart/form-data") {
			if e := r.ParseMultipartForm(76 << 20); e != nil {
				return nil, e
			}
		} else {
			if e := r.ParseForm(); e != nil {
				return nil, e
			}
		}
		body := map[string]any{}
		for k, values := range r.PostForm {
			if len(values) == 0 {
				continue
			}
			name := strings.TrimSuffix(k, "[]")
			if strings.HasSuffix(k, "[]") || len(values) > 1 {
				body[name] = values
			} else {
				body[name] = values[0]
			}
		}
		return body, nil
	}
	var m map[string]any
	if e := json.NewDecoder(r.Body).Decode(&m); e != nil {
		return nil, e
	}
	if m == nil {
		return nil, errors.New("expected json object")
	}
	return m, nil
}
func str(v any) string {
	if v == nil {
		return ""
	}
	return fmt.Sprint(v)
}
func uintID(v any) uint64 { n, _ := strconv.ParseUint(str(v), 10, 64); return n }
func ids(v any) []uint64 {
	a := []uint64{}
	if v == nil {
		return a
	}
	switch x := v.(type) {
	case []any:
		for _, z := range x {
			if id := uintID(z); id > 0 {
				a = append(a, id)
			}
		}
	case []string:
		for _, z := range x {
			if id := uintID(z); id > 0 {
				a = append(a, id)
			}
		}
	default:
		if id := uintID(x); id > 0 {
			a = append(a, id)
		}
	}
	return a
}
func (h *Handler) handleError(w http.ResponseWriter, e error) {
	if e == nil {
		return
	}
	if strings.Contains(e.Error(), "Duplicate entry") {
		writeErr(w, 409, "Gagal", "Data sudah ada")
		return
	}
	if strings.Contains(e.Error(), "record not found") {
		writeErr(w, 401, "Data tidak ditemukan", "Data tidak ditemukan")
		return
	}
	log.Printf("db/usecase error: %v", e)
	writeErr(w, 500, "Server Error", "Failed to process data")
}
func (h *Handler) requiresAdminMenu(ctx context.Context, route Route) bool {
	if route.Auth != "admin" || (route.Table != "admins" && route.Table != "roles") {
		return true
	}
	a, e := h.Identity.Repo.AdminByID(ctx, ActorFrom(ctx).ID)
	if e != nil {
		return false
	}
	needed := "admins"
	if route.Table == "roles" {
		needed = "roles"
	}
	for _, role := range a.Roles {
		if role.Name == "Super Admin" {
			return true
		}
		for _, menu := range role.Menus {
			if menu.Route != nil && *menu.Route == needed {
				return true
			}
		}
	}
	return false
}
func (h *Handler) definitions() map[string]map[string]bool { return entity.AllowedColumns() }
