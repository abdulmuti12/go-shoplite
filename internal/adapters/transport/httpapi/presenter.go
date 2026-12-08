package httpapi

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/theluxuryasia/api-backend-lap-go/internal/domain/entity"
)

var resourceFields = map[string][]string{
	"admins":         {"id", "name", "email", "role", "status", "last_login", "created_at", "updated_at"},
	"roles":          {"id", "name", "created_at", "updated_at"},
	"product":        {"id", "name", "sku_product", "stock", "price", "category", "product_type", "status", "brand", "mades", "image1"},
	"brands":         {"id", "name", "note", "image", "description", "created_at", "updated_at", "link"},
	"category":       {"id", "name", "created_at", "image"},
	"banner":         {"id", "name", "decription", "note", "type", "file", "file2", "file3", "file4", "created_at", "updated_at"},
	"promotions":     {"id", "name", "description", "note", "type", "status", "brand", "file", "file2", "file3", "file4", "file5", "created_at", "updated_at"},
	"press_releases": {"id", "name", "description", "type", "brand", "status", "file", "file2", "file3", "file4", "file5", "press_release_date", "created_at", "updated_at"},
	"projects":       {"id", "name", "brand_id", "description", "note", "type", "category", "architect", "location", "photo_created", "select", "file", "file2", "file3", "file4", "file5", "file6", "file7", "file8", "file9", "file10", "designer", "project_time", "created_at", "updated_at"},
	"catalogs":       {"id", "name", "brand", "description", "type", "cover", "file", "created_at", "updated_at"},
	"made":           {"id", "name", "description", "file", "created_at", "updated_at"},
	"logos":          {"id", "description", "image", "is_active"},
	"contact_us":     {"id", "name", "email", "phone_number", "description", "created_at", "updated_at"},
	"customers":      {"id", "name", "full_name", "email", "phone_number", "status"},
	"order":          {"id", "order_code", "id_product", "qty", "status", "customer_id", "description", "created_at", "updated_at"},
	"transaction":    {"id", "transaction_code", "order_id", "total_payment", "status", "payment_status", "note", "address_id", "created_at", "updated_at"},
}
var detailFields = map[string][]string{
	"admins":         {"id", "name", "email", "role", "status", "last_login", "created_at", "updated_at"},
	"roles":          {"id", "name", "created_at", "updated_at", "menu"},
	"product":        {"id", "name", "sku_product", "stock", "price", "brand", "category", "mades", "description", "dimention", "color", "product_type", "status", "image1", "image2", "image3", "image4", "image5", "image6", "created_at", "updated_at"},
	"brands":         {"id", "name", "image", "note", "description", "created_at", "updated_at", "link"},
	"projects":       {"id", "name", "brand", "description", "note", "type", "category", "architect", "location", "photo_created", "select", "file", "file2", "file3", "file4", "file5", "file6", "file7", "file8", "file9", "file10", "designer", "project_time", "created_at", "updated_at"},
	"promotions":     {"id", "name", "description", "note", "type", "brand", "file", "file2", "file3", "file4", "file5", "created_at", "updated_at"},
	"catalogs":       {"id", "name", "brand", "description", "type", "cover", "file", "created_at", "updated_at"},
	"press_releases": {"id", "name", "description", "type", "brand", "status", "file", "file2", "file3", "file4", "file5", "press_release_date", "created_at", "updated_at"},
	"banner":         {"id", "name", "description", "note", "type", "title", "title2", "title3", "title4", "title5", "file", "file2", "file3", "file4", "file5", "file6", "file7", "created_at", "updated_at"},
}

func (h *Handler) asset(v any) any {
	s := str(v)
	if s == "" {
		return nil
	}
	if strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://") {
		return s
	}
	return h.Config.AppURL + "/storage/" + strings.TrimLeft(s, "/")
}
func (h *Handler) relatedName(ctx context.Context, table string, id any) any {
	if id == nil || str(id) == "" {
		return nil
	}
	rows, e := h.CRUD.Repo.All(ctx, table, map[string]any{"id": id})
	if e != nil || len(rows) == 0 {
		return nil
	}
	return rows[0]["name"]
}
func (h *Handler) productMadeIDs(ctx context.Context, id uint64) []uint64 {
	rows, e := h.CRUD.Repo.All(ctx, "product_made", map[string]any{"product_id": id})
	if e != nil {
		return []uint64{}
	}
	vals := []uint64{}
	for _, r := range rows {
		vals = append(vals, uintID(r["made_id"]))
	}
	return vals
}
func (h *Handler) madeSummary(ctx context.Context, id uint64) []map[string]any {
	ids := h.productMadeIDs(ctx, id)
	a := make([]map[string]any, 0, len(ids))
	for _, m := range ids {
		rows, e := h.CRUD.Repo.All(ctx, "made", map[string]any{"id": m})
		if e == nil && len(rows) > 0 {
			a = append(a, map[string]any{"id": m, "name": rows[0]["name"]})
		}
	}
	return a
}
func (h *Handler) present(r *http.Request, table string, raw map[string]any, detail bool) map[string]any {
	fields := resourceFields[table]
	if detail {
		if ff, ok := detailFields[table]; ok {
			fields = ff
		}
	}
	if fields == nil {
		fields = []string{}
		for k := range raw {
			if k != "password" && k != "remember_token" {
				fields = append(fields, k)
			}
		}
	}
	result := map[string]any{}
	for _, k := range fields {
		result[k] = raw[k]
	}
	ctx := r.Context()
	switch table {
	case "admins":
		id := uintID(raw["id"])
		a, e := h.Identity.Repo.AdminByID(ctx, id)
		if e == nil && len(a.Roles) > 0 {
			result["role"] = a.Roles[0].Name
		}
	case "roles":
		if detail {
			v, e := h.Roles.Edit(ctx, uintID(raw["id"]))
			if e == nil { // detail mapper wraps selected role menu and route fields
				list, _ := v["menus"].([]map[string]any)
				chosen := []map[string]any{}
				for _, x := range list {
					if x["selected"] == true {
						chosen = append(chosen, map[string]any{"id": x["id"], "name": x["name"], "route": nil})
					}
				}
				result["menu"] = map[string]any{"menu": chosen}
			}
		}
	case "product":
		presentProductPricing(result, raw)
		result["brand"] = h.relatedName(ctx, "brands", raw["brand_id"])
		result["category"] = h.relatedName(ctx, "category", raw["category_id"])
		result["mades"] = h.madeSummary(ctx, uintID(raw["id"]))
		if detail {
			result["size"] = raw["size"]
			if b, e := h.CRUD.Repo.All(ctx, "brands", map[string]any{"id": raw["brand_id"]}); e == nil && len(b) > 0 {
				result["brand_link"] = b[0]["link"]
			}
		}
		if detail && (strings.HasPrefix(r.URL.Path, "/api/product/") || strings.HasPrefix(r.URL.Path, "/api/customers/product/")) {
			result["recomended_products"] = h.recommended(ctx, raw["product_type"])
		}
	case "catalogs", "press_releases", "promotions", "projects":
		result["brand"] = h.relatedName(ctx, "brands", raw["brand_id"])
	}
	// Source resource intentionally has image URLs for only selected resource fields.
	image := func(k string) {
		if v, ok := result[k]; ok {
			result[k] = h.asset(v)
		}
	}
	switch table {
	case "product":
		for _, k := range []string{"image1", "image2", "image3", "image4", "image5", "image6"} {
			image(k)
		}
	case "category", "logos":
		image("image")
	case "catalogs", "promotions", "press_releases":
		image("file")
	case "brands":
		if detail {
			image("image")
		}
	case "projects", "banner":
		if detail {
			for k := range result {
				if strings.HasPrefix(k, "file") {
					image(k)
				}
			}
		}
	}
	if table == "logos" {
		result["is_active"] = uintID(raw["is_active"]) == 1 || str(raw["is_active"]) == "true"
	}
	return result
}

func presentProductPricing(result, raw map[string]any) {
	discount, _ := entity.ParseDiscount(str(raw["discount_percent"]))
	price, _ := strconv.ParseInt(str(raw["price"]), 10, 64)
	result["discount_percent"] = discount.Percent()
	result["sale_price"] = discount.SalePrice(price)
}
func (h *Handler) recommended(ctx context.Context, typ any) []map[string]any {
	records, e := h.CRUD.Repo.All(ctx, "product", map[string]any{"product_type": typ})
	if e != nil {
		return []map[string]any{}
	}
	out := []map[string]any{}
	for _, r := range records {
		if len(out) >= 4 {
			break
		}
		out = append(out, map[string]any{"id": r["id"], "name": r["name"], "image1": h.asset(r["image1"]), "brand": h.relatedName(ctx, "brands", r["brand_id"])})
	}
	return out
}
