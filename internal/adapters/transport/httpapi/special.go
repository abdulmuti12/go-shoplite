package httpapi

import (
	"fmt"
	"github.com/theluxuryasia/api-backend-lap-go/internal/domain/ports"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var colorNames = []string{"Red", "Green", "Blue", "Yellow", "Cyan", "Magenta", "Black", "White", "Gray", "Orange", "Purple", "Pink", "Brown", "Lime", "Olive", "Teal", "Navy", "Maroon", "Silver", "Gold", "Beige"}

func (h *Handler) special(w http.ResponseWriter, r *http.Request, route Route, args map[string]string) {
	ctx := r.Context()
	act := route.Action
	switch act {
	case "checkout", "checkout-receipt":
		h.customerCheckout(w, r, args["id"])
		return
	case "admin-login", "customer-login", "register", "admin-me", "customer-me", "logout", "change-password", "social-register", "social-login":
		h.auth(w, r, act)
		return
	case "forgot-password", "reset-password":
		h.passwordReset(w, r, act)
		return
	case "ok":
		jsonOut(w, 200, "ok")
		return
	case "get-brand", "get-category", "get-material", "get-role", "get-menu", "part-color", "part-type":
		if act == "part-type" {
			success(w, []string{"Custom Made", "Pre Order", "Limited Edition", "Sales Stock", "Ready Stock"}, "Success Load Data")
			return
		}
		if act == "part-color" {
			a := []map[string]string{}
			for _, color := range colorNames {
				a = append(a, map[string]string{"color": color})
			}
			success(w, a, "Success Load Data")
			return
		}
		table := "brands"
		if act == "get-category" {
			table = "category"
		}
		if act == "get-role" {
			table = "roles"
		}
		if act == "get-menu" {
			table = "menus"
		}
		if act == "get-material" {
			table = "made"
		}
		// Master data is cache-friendly: read hot, written rarely. Invalidate on writes
		// (see invalidateTable in crud.go) so stale reads never outlive a save.
		key := "master:" + table
		if cached, ok := h.Cache.Get(key); ok {
			out := cached.([]map[string]any)
			h.setHeaderCache(w, h.Config.CacheTTLSeconds, true)
			msg := "Data berhasil diambil"
			if act == "get-menu" {
				msg = "Data LoadSuccess"
			}
			if strings.HasPrefix(r.URL.Path, "/api/part-") {
				msg = "Success Load Data"
			}
			success(w, out, msg)
			return
		}
		all, e := h.CRUD.Repo.All(ctx, table, map[string]any{})
		if e != nil {
			h.handleError(w, e)
			return
		}
		out := []map[string]any{}
		for _, item := range all {
			v := map[string]any{"id": item["id"], "name": item["name"]}
			out = append(out, v)
		}
		h.Cache.SetDefault(key, out)
		h.setHeaderCache(w, h.Config.CacheTTLSeconds, true)
		msg := "Data berhasil diambil"
		if act == "get-menu" {
			msg = "Data LoadSuccess"
		}
		if strings.HasPrefix(r.URL.Path, "/api/part-") {
			msg = "Success Load Data"
		}
		success(w, out, msg)
		return
	case "role-edit":
		data, e := h.Roles.Edit(ctx, uintID(args["id"]))
		if e != nil {
			h.handleError(w, e)
			return
		}
		success(w, data, "Data LoadSuccess")
		return
	case "active-logo":
		rows, e := h.CRUD.Repo.All(ctx, "logos", map[string]any{"is_active": true})
		if e != nil {
			h.handleError(w, e)
			return
		}
		if len(rows) == 0 {
			success(w, nil, "Success Load Data")
			return
		}
		success(w, h.present(r, "logos", rows[0], false), "Success Load Data")
		return
	case "logo-set-active":
		id := uintID(args["id"])
		if _, e := h.CRUD.Find(ctx, "logos", id); e != nil {
			h.handleError(w, e)
			return
		}
		if e := h.Content.SetActiveLogo(ctx, id); e != nil {
			h.handleError(w, e)
			return
		}
		success(w, nil, "Logo berhasil diaktifkan")
		return
	case "dashboard":
		key := "dashboard:counts"
		if cached, ok := h.Cache.Get(key); ok {
			h.setHeaderCache(w, 60, false) // dashboard counts are cheap to revalidate; short cache
			success(w, cached, "Dashboard data retrieved successfully")
			return
		}
		tables := map[string]string{"total_products": "product", "total_categories": "category", "total_brands": "brands", "total_customers": "customers", "total_admins": "admins", "total_role": "roles"}
		counts := map[string]any{}
		for k, table := range tables {
			n, e := h.CRUD.Count(ctx, table, nil)
			if e != nil {
				h.handleError(w, e)
				return
			}
			counts[k] = n
		}
		h.Cache.Set(key, counts, 60*time.Second)
		h.setHeaderCache(w, 60, false)
		success(w, counts, "Dashboard data retrieved successfully")
		return
	case "users", "settings":
		success(w, map[string]string{"message": strings.Title(act) + " Page"}, "")
		return
	case "home-banner":
		key := "banner:active"
		if cached, ok := h.Cache.Get(key); ok {
			h.setHeaderCache(w, h.Config.CacheTTLSeconds, true)
			success(w, cached, "Success Load Slides")
			return
		}
		rows, e := h.CRUD.Repo.All(ctx, "banner", map[string]any{"status": "Active"})
		if e != nil {
			h.handleError(w, e)
			return
		}
		slides := []map[string]any{}
		for _, b := range rows {
			for i := 1; i <= 5; i++ {
				suffix := ""
				if i > 1 {
					suffix = strconv.Itoa(i)
				}
				src := h.asset(b["file"+suffix])
				if src == nil {
					continue
				}
				title, note := b["title"+suffix], b["note"+suffix]
				if title == nil {
					title = ""
				}
				if note == nil {
					note = ""
				}
				typ := b["type"]
				if typ == nil {
					typ = "main"
				}
				slides = append(slides, map[string]any{"src": src, "alt": b["name"], "type": typ, "title": title, "subtitle": " ", "description": note, "tag": ""})
			}
		}
		h.Cache.SetDefault(key, slides)
		h.setHeaderCache(w, h.Config.CacheTTLSeconds, true)
		success(w, slides, "Success Load Slides")
		return
	case "customer-promotion":
		key := "promo:active"
		if cached, ok := h.Cache.Get(key); ok {
			h.setHeaderCache(w, h.Config.CacheTTLSeconds, true)
			success(w, cached, "Success Load Data")
			return
		}
		page, e := h.CRUD.List(ctx, "promotions", map[string]string{"status": "active"}, 1, 1)
		if e != nil {
			h.handleError(w, e)
			return
		}
		if len(page.Rows) == 0 {
			h.Cache.SetDefault(key, nil)
			success(w, nil, "Success Load Data")
			return
		}
		row := page.Rows[0]
		result := map[string]any{"id": row["id"], "name": row["name"], "description": row["description"], "file": row["file"]}
		h.Cache.SetDefault(key, result)
		h.setHeaderCache(w, h.Config.CacheTTLSeconds, true)
		success(w, result, "Success Load Data")
		return
	case "press-release":
		key := "press:latest3"
		if cached, ok := h.Cache.Get(key); ok {
			h.setHeaderCache(w, h.Config.CacheTTLSeconds, true)
			success(w, cached, "Success Load Data")
			return
		}
		// Fetch exactly 3 in SQL (Repo.List caps the LIMIT) instead of Repo.All
		// loading every row then slicing in memory.
		page, e := h.CRUD.Repo.List(ctx, ports.Query{Table: "press_releases", Page: 1, PerPage: 3, Order: "id DESC"})
		if e != nil {
			h.handleError(w, e)
			return
		}
		rows := page.Rows
		h.Cache.SetDefault(key, rows)
		h.setHeaderCache(w, h.Config.CacheTTLSeconds, true)
		success(w, rows, "Success Load Data")
		return
	case "subscribe":
		body, e := parseJSON(r)
		if e != nil {
			writeErr(w, 400, "Validation Error", e.Error())
			return
		}
		email := str(body["email"])
		if !validEmail(email) {
			jsonOut(w, 400, map[string]any{"error": map[string]any{"email": []string{"Invalid email"}}})
			return
		}
		found, e := h.CRUD.Repo.All(ctx, "email_subscribers", map[string]any{"email": email})
		if e != nil {
			h.handleError(w, e)
			return
		}
		if len(found) > 0 {
			jsonOut(w, 400, map[string]any{"error": map[string]any{"email": []string{"Email already exists"}}})
			return
		}
		row, e := h.CRUD.Save(ctx, "email_subscribers", nil, map[string]any{"email": email})
		if e != nil {
			h.handleError(w, e)
			return
		}
		jsonOut(w, 201, map[string]any{"status": true, "message": "Email Sudah Ada", "data": row})
		return
	case "project-list":
		key := "project:latest6"
		if cached, ok := h.Cache.Get(key); ok {
			h.setHeaderCache(w, h.Config.CacheTTLSeconds, true)
			success(w, cached, "Data berhasil diambil")
			return
		}
		// LIMIT 6 in SQL via List, not load-all-then-slice.
		page, e := h.CRUD.Repo.List(ctx, ports.Query{Table: "projects", Filters: map[string]string{"select": "true"}, Page: 1, PerPage: 6, Order: "id DESC"})
		if e != nil {
			h.handleError(w, e)
			return
		}
		rows := page.Rows
		h.Cache.SetDefault(key, rows)
		h.setHeaderCache(w, h.Config.CacheTTLSeconds, true)
		success(w, rows, "Data berhasil diambil")
		return
	case "contact-legacy":
		// Laravel's GET /customers/contact_us/{id} points to OurProjectController::store,
		// which has no store method. Preserve failure rather than invent side effects.
		writeErr(w, 404, "Not Found", "Route handler not defined in original Laravel controller")
		return
	case "get-province", "get-city", "get-districts", "get-subdistrict", "get-postal-code":
		h.location(w, r, act)
		return
	case "create-address", "get-addresses", "delete-address":
		h.address(w, r, act)
		return
	default:
		writeErr(w, 404, "Not Found", fmt.Sprintf("Handler not implemented for %s", act))
	}
}
func (h *Handler) location(w http.ResponseWriter, r *http.Request, act string) {
	table := "master_province"
	filters := map[string]any{}
	first := false
	if act != "get-province" {
		body, e := parseJSON(r)
		if e != nil {
			writeErr(w, 422, "Validation Error", e.Error())
			return
		}
		switch act {
		case "get-city":
			table = "master_city"
			filters["prov_id"] = body["prov_id"]
		case "get-districts":
			table = "master_district"
			filters["city_id"] = body["city_id"]
		case "get-subdistrict":
			table = "master_subdistrict"
			filters["dis_id"] = body["dis_id"]
		case "get-postal-code":
			table = "master_postal_code"
			first = true
			for _, k := range []string{"prov_id", "city_id", "dis_id", "subdis_id"} {
				filters[k] = body[k]
			}
		}
	}
	rows, e := h.CRUD.Repo.All(r.Context(), table, filters)
	if e != nil {
		h.handleError(w, e)
		return
	}
	if first {
		if len(rows) == 0 {
			success(w, nil, "Success Load Data")
		} else {
			success(w, rows[0], "Success Load Data")
		}
		return
	}
	success(w, rows, "Success Load Data")
}
func (h *Handler) address(w http.ResponseWriter, r *http.Request, act string) {
	ctx := r.Context()
	id := ActorFrom(ctx).ID
	if act == "get-addresses" {
		rows, e := h.CRUD.Repo.All(ctx, "addresses", map[string]any{"user_id": id})
		if e != nil {
			h.handleError(w, e)
			return
		}
		success(w, rows, "Success Load Addresses")
		return
	}
	body, e := parseJSON(r)
	if e != nil {
		writeErr(w, 422, "Validation Error", e.Error())
		return
	}
	if act == "delete-address" {
		rid := uintID(body["id"])
		rows, e := h.CRUD.Repo.All(ctx, "addresses", map[string]any{"id": rid, "user_id": id})
		if e != nil {
			h.handleError(w, e)
			return
		}
		if len(rows) == 0 {
			writeErr(w, 401, "Not Found", "Address not found or access denied")
			return
		}
		if e = h.CRUD.Delete(ctx, "addresses", rid); e != nil {
			h.handleError(w, e)
			return
		}
		success(w, nil, "Address deleted")
		return
	}
	for _, k := range []string{"recipient_name", "phone", "address_line", "province_id", "province_name", "city_id", "city_name", "district_id", "district_name", "subdistrict_id", "subdistrict_name", "postal_code"} {
		if str(body[k]) == "" {
			writeErr(w, 422, "Validation Error", k+" wajib diisi")
			return
		}
	}
	body["user_id"] = id
	if str(body["is_default"]) == "true" { // per-user default reset via service: avoid scope-less update
		old, e := h.CRUD.Repo.All(ctx, "addresses", map[string]any{"user_id": id})
		if e != nil {
			h.handleError(w, e)
			return
		}
		for _, a := range old {
			if _, e = h.CRUD.Save(ctx, "addresses", uintID(a["id"]), map[string]any{"is_default": false}); e != nil {
				h.handleError(w, e)
				return
			}
		}
	}
	row, e := h.CRUD.Save(ctx, "addresses", nil, body)
	if e != nil {
		h.handleError(w, e)
		return
	}
	success(w, row, "Address created successfully")
}

// setHeaderCache sets HTTP cache-control headers for the given response.
// When `public` is true, the response may be shared / stored by proxies.
func (h *Handler) setHeaderCache(w http.ResponseWriter, maxAgeSeconds int, public bool) {
	if maxAgeSeconds <= 0 {
		return
	}
	kind := "private"
	if public {
		kind = "public"
	}
	w.Header().Set("Cache-Control", fmt.Sprintf("%s, max-age=%d, must-revalidate", kind, maxAgeSeconds))
}

var _ = time.Now
var _ = ports.Page{}
