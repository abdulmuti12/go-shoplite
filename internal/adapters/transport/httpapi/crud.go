package httpapi

import (
	"crypto/rand"
	"encoding/binary"
	"github.com/theluxuryasia/api-backend-lap-go/internal/application/identity"
	"github.com/theluxuryasia/api-backend-lap-go/internal/domain/entity"
	"github.com/theluxuryasia/api-backend-lap-go/internal/domain/ports"
	"net/http"
	"strconv"
	"strings"
)

func (h *Handler) crud(w http.ResponseWriter, r *http.Request, route Route, args map[string]string) {
	if !h.requiresAdminMenu(r.Context(), route) {
		writeErr(w, 401, "Akses ditolak", "Tidak memiliki akses ke menu ini")
		return
	}
	table := route.Table
	id := uintID(args["id"])
	if args["id"] != "" && id == 0 {
		writeErr(w, 404, "Data tidak ditemukan", "Invalid ID")
		return
	}
	isPublic := route.Auth == ""
	isCustomer := strings.HasPrefix(r.URL.Path, "/api/customers/")
	switch route.Action {
	case "index":
		q := map[string]string{}
		for k, v := range r.URL.Query() {
			if len(v) > 0 {
				q[k] = v[0]
			}
		}
		search := q["search"]
		delete(q, "search")
		from := q["created_from"]
		delete(q, "created_from")
		to := q["created_to"]
		delete(q, "created_to")
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		if page < 1 {
			page = 1
		}
		size := 10
		if isPublic || isCustomer {
			size = 12
		}
		if table == "projects" && isPublic {
			size = 9
		}
		if isPublic && table == "product" {
			q["status"] = "active"
		}
		p, e := h.CRUD.List(r.Context(), table, q, search, from, to, page, size)
		if e != nil {
			h.handleError(w, e)
			return
		}
		if (isPublic || isCustomer) && table == "product" {
			// Cart eligibility gate: only products that are active, priced, and in
			// stock are returned to the customer-facing catalog so unpriced or
			// out-of-stock rows can't be added to a cart.
			filtered := make([]map[string]any, 0, len(p.Rows))
			for _, x := range p.Rows {
				if price := uintID(x["price"]); price > 0 && price <= entity.MaxRupiah && uintID(x["stock"]) > 0 {
					filtered = append(filtered, x)
				}
			}
			p.Rows = filtered
		}
		rows := make([]map[string]any, 0, len(p.Rows))
		for _, x := range p.Rows {
			rows = append(rows, h.present(r, table, x, false))
		}
		pageData := paginate(r, p, rows)
		if r.URL.Query().Get("raw") == "true" || r.URL.Query().Get("raw") == "1" {
			pageData = map[string]any{"data": rows}
		}
		// Role Laravel index intentionally has no outer success wrapper.
		if table == "roles" {
			jsonOut(w, 200, map[string]any{"data": map[string]any{"data": rows}, "meta": pageData["meta"], "links": pageData["links"]})
			return
		}
		if table == "admins" || isPublic || isCustomer {
			if r.URL.Query().Get("raw") == "" {
				pageData = flattenPagination(pageData)
			}
		}
		msg := "Data berhasil diambil"
		if isPublic || isCustomer {
			msg = "Success Load Data"
		}
		success(w, pageData, msg)
	case "show", "edit":
		row, e := h.CRUD.Find(r.Context(), table, id)
		if e != nil {
			h.handleError(w, e)
			return
		}
		// Customer private resources must never show another customer's profile/orders.
		if route.Auth == "customer" && (table == "customers" && id != ActorFrom(r.Context()).ID || table == "order" && uintID(row["customer_id"]) != ActorFrom(r.Context()).ID) {
			writeErr(w, 403, "Akses ditolak", "Access denied")
			return
		}
		detail := h.present(r, table, row, true)
		if route.Action == "show" && table != "category" && table != "logos" && table != "contact_us" && table != "customers" && table != "order" && table != "transaction" && table != "banner" && table != "made" {
			detail = map[string]any{"general": detail}
		}
		if route.Action == "edit" && table == "product" {
			detail["brand_id"] = row["brand_id"]
			detail["category_id"] = row["category_id"]
			detail["made_ids"] = h.productMadeIDs(r.Context(), id)
		}
		success(w, detail, "Success Load Data")
	case "store", "update":
		body, e := parseJSON(r)
		if e != nil {
			writeErr(w, 422, "Validation Error", e.Error())
			return
		}
		if (table == "admins" || table == "roles" || table == "product" || table == "brands" || table == "category") && strings.TrimSpace(str(body["name"])) == "" {
			writeErr(w, 422, "Validation Error", "name wajib diisi")
			return
		}
		if table == "admins" {
			pwd := str(body["password"])
			if route.Action == "store" && pwd == "" {
				writeErr(w, 422, "Validation Error", "password wajib diisi")
				return
			}
			if pwd != "" {
				hash, e := identity.Hash(pwd)
				if e != nil {
					writeErr(w, 422, "Validation Error", e.Error())
					return
				}
				body["password"] = hash
			}
		}
		if table == "product" && route.Action == "store" { // Laravel generates random 7-digit product IDs, not auto increment.
			var buf [4]byte
			if _, e := rand.Read(buf[:]); e != nil {
				h.handleError(w, e)
				return
			}
			body["id"] = 1000000 + int(binary.BigEndian.Uint32(buf[:])%9000000)
		}
		if table == "product" {
			if value, exists := body["discount_percent"]; exists {
				discount, err := entity.ParseDiscount(str(value))
				if err != nil {
					writeErr(w, 422, "Validation Error", err.Error())
					return
				}
				body["discount_percent"] = discount.Percent()
			} else if route.Action == "store" {
				body["discount_percent"] = 0
			}
			// Multipart form submissions encode stock and price as strings.
			// Omitted fields keep their existing value on update.
			for _, key := range []string{"stock", "price"} {
				if _, provided := body[key]; !provided && route.Action == "update" {
					continue
				}
				switch v := body[key].(type) {
				case float64:
					if key == "price" && (v < 0 || v > entity.MaxRupiah || v != float64(int64(v))) {
						writeErr(w, 422, "Validation Error", "Harga harus berupa rupiah bulat yang valid.")
						return
					}
					body[key] = int64(v)
				case string:
					trimmed := strings.TrimSpace(v)
					if n, err := strconv.ParseInt(trimmed, 10, 64); err == nil && n >= 0 {
						if key == "price" && n > entity.MaxRupiah {
							writeErr(w, 422, "Validation Error", "Harga harus berupa rupiah bulat yang valid.")
							return
						}
						body[key] = n
					} else {
						if key == "price" && trimmed != "" {
							writeErr(w, 422, "Validation Error", "Harga harus berupa rupiah bulat yang valid.")
							return
						}
						body[key] = int64(0)
					}
				case nil:
					body[key] = int64(0)
				}
			}
		}
		// Internal-only fields are processed as relations, not sent as product columns.
		menuIDs, roleIDs, productMadeIDs := ids(body["menus"]), ids(body["role_id"]), ids(body["made_ids"])
		_, hasRoles := body["role_id"]
		if len(productMadeIDs) == 0 && body["made_id"] != nil {
			productMadeIDs = ids(body["made_id"])
		}
		if len(productMadeIDs) > 0 && table == "product" {
			body["made_id"] = productMadeIDs[0]
		}
		for _, k := range []string{"menus", "role_id", "made_ids", "color_product", "confirm_password"} {
			delete(body, k)
		}
		if r.MultipartForm != nil {
			for key, f := range r.MultipartForm.File {
				if len(f) == 0 {
					continue
				}
				if table == "product" && key == "discount_percent" {
					writeErr(w, 422, "Validation Error", entity.ErrDiscount.Error())
					return
				}
				if !h.definitions()[table][key] {
					continue
				}
				relative, e := h.Upload.Store(f[0], table, key)
				if e != nil {
					writeErr(w, 422, "Upload failed", e.Error())
					return
				}
				body[key] = relative
			}
		}
		var record map[string]any
		if route.Action == "store" {
			record, e = h.CRUD.Save(r.Context(), table, nil, body)
		} else {
			record, e = h.CRUD.Save(r.Context(), table, id, body)
		}
		if e != nil {
			h.handleError(w, e)
			return
		}
		rowID := uintID(record["id"])
		if rowID == 0 {
			rowID = id
		}
		if table == "roles" {
			if e = h.Roles.Sync(r.Context(), rowID, menuIDs); e != nil {
				h.handleError(w, e)
				return
			}
		}
		if table == "admins" && (hasRoles || route.Action == "store") {
			if e = h.Roles.Repo.SetAdminRoles(r.Context(), rowID, roleIDs); e != nil {
				h.handleError(w, e)
				return
			}
		}
		if table == "product" && len(productMadeIDs) > 0 {
			if e = h.Catalog.SyncMades(r.Context(), rowID, productMadeIDs); e != nil {
				h.handleError(w, e)
				return
			}
		}
		if table == "roles" && route.Action == "update" {
			jsonOut(w, 200, map[string]any{"success": true, "message": "Role updated successfully.", "data": record})
			return
		}
		if table == "admins" {
			delete(record, "password")
		}
		if table == "product" {
			presentProductPricing(record, record)
		}
		// Any write to a master table invalidates its cached copy so the next
		// read serves fresh data (see special.go master:* keys).
		h.invalidateTable(table)
		msg := "Tambah data berhasil"
		if route.Action == "update" {
			msg = "Update berhasil"
		}
		if table == "product" && route.Action == "store" {
			msg = "Add Product Success"
		}
		success(w, record, msg)
	case "destroy":
		e := h.CRUD.Delete(r.Context(), table, id)
		if e != nil {
			h.handleError(w, e)
			return
		}
		h.invalidateTable(table)
		success(w, nil, "Data berhasil dihapus")
	}
}
func (h *Handler) invalidateTable(table string) {
	// Each write invalidates the master:* key for its table, plus the
	// banner/promo/press/project keys that project reads off it.
	if h.Cache == nil {
		return
	}
	h.Cache.Invalidate("master:" + table)
	switch table {
	case "banner":
		h.Cache.Invalidate("banner:")
	case "promotions":
		h.Cache.Invalidate("promo:")
	case "press_releases":
		h.Cache.Invalidate("press:")
	case "projects":
		h.Cache.Invalidate("project:")
	}
	// Dashboard counts are cheap to recompute — drop them on any write.
	h.Cache.Invalidate("dashboard:")
}
func paginate(r *http.Request, p ports.Page, rows []map[string]any) map[string]any {
	totalPages := int((p.Total + int64(p.PerPage) - 1) / int64(p.PerPage))
	if totalPages < 1 {
		totalPages = 1
	}
	base := r.URL.Scheme + "://" + r.Host + r.URL.Path
	if !strings.HasPrefix(base, "http") {
		base = "http://" + r.Host + r.URL.Path
	}
	url := func(i int) any {
		if i < 1 || i > totalPages {
			return nil
		}
		return base + "?page=" + strconv.Itoa(i)
	}
	from, to := any(nil), any(nil)
	if p.Total > 0 && len(rows) > 0 {
		from = (p.Page-1)*p.PerPage + 1
		to = from.(int) + len(rows) - 1
	}
	meta := map[string]any{"current_page": p.Page, "from": from, "last_page": totalPages, "path": base, "per_page": p.PerPage, "to": to, "total": p.Total}
	links := map[string]any{"first": url(1), "last": url(totalPages), "prev": url(p.Page - 1), "next": url(p.Page + 1)}
	return map[string]any{"data": map[string]any{"data": rows}, "meta": meta, "links": links}
}
func flattenPagination(p map[string]any) map[string]any {
	// Laravel's customer/admin list responses flatten the collection and metadata.
	inner, _ := p["data"].(map[string]any)
	res := map[string]any{"data": inner["data"]}
	meta, _ := p["meta"].(map[string]any)
	for k, v := range meta {
		res[k] = v
	}
	links, _ := p["links"].(map[string]any)
	res["first_page_url"] = links["first"]
	res["last_page_url"] = links["last"]
	res["prev_page_url"] = links["prev"]
	res["next_page_url"] = links["next"]
	return res
}
