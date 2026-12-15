package httpapi

import (
	"context"
	"encoding/json"
	"github.com/theluxuryasia/api-backend-lap-go/internal/application/checkout"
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
	"transaction":    {"id", "transaction_code", "order_id", "total_payment", "shipping_cost", "shipping_courier", "shipping_service", "shipping_service_name", "shipping_etd", "amount_waiting", "checkout_managed", "can_cancel", "payment_due_at", "tracking_number", "tracking_courier", "shipped_at", "delivered_at", "refunded_at", "status", "payment_status", "note", "address_id", "customer_name", "address_info", "created_at", "updated_at"},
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
func (h *Handler) customerIDFor(ctx context.Context, row map[string]any) any {
	if c := row["customer_id"]; c != nil {
		return c
	}
	if o := row["order_id"]; o != nil {
		return h.relatedID(ctx, "order", o, "customer_id")
	}
	if a := row["address_id"]; a != nil {
		return h.relatedID(ctx, "addresses", a, "user_id")
	}
	return nil
}
func (h *Handler) relatedID(ctx context.Context, table string, id any, field string) any {
	if id == nil || str(id) == "" {
		return nil
	}
	rows, e := h.CRUD.Repo.All(ctx, table, map[string]any{"id": id})
	if e != nil || len(rows) == 0 {
		return nil
	}
	return rows[0][field]
}
func (h *Handler) customerName(ctx context.Context, row map[string]any) any {
	id := h.customerIDFor(ctx, row)
	if id == nil {
		return nil
	}
	rows, e := h.CRUD.Repo.All(ctx, "customers", map[string]any{"id": id})
	if e != nil || len(rows) == 0 {
		return nil
	}
	if name := str(rows[0]["name"]); name != "" {
		return name
	}
	return rows[0]["full_name"]
}
func (h *Handler) addressSummary(ctx context.Context, row map[string]any) any {
	id := row["address_id"]
	if id == nil || str(id) == "" {
		return nil
	}
	rows, e := h.CRUD.Repo.All(ctx, "addresses", map[string]any{"id": id})
	if e != nil || len(rows) == 0 {
		return nil
	}
	a := rows[0]
	city := str(a["city_name"])
	if city == "" {
		city = str(a["city"])
	}
	province := str(a["province_name"])
	if province == "" {
		province = str(a["province"])
	}
	district := str(a["district_name"])
	if district == "" {
		district = str(a["district"])
	}
	parts := []string{}
	if line := str(a["address_line"]); line != "" {
		parts = append(parts, line)
	}
	if district != "" {
		parts = append(parts, district)
	}
	if city != "" {
		parts = append(parts, city)
	}
	if province != "" {
		parts = append(parts, province)
	}
	if p := str(a["postal_code"]); p != "" {
		parts = append(parts, "Kodepos "+p)
	}
	if r := str(a["recipient_name"]); r != "" {
		parts = append(parts, "Atensi: "+r)
	}
	return strings.Join(parts, ", ")
}
func (h *Handler) transactionProducts(r *http.Request, row map[string]any, detail bool) []map[string]any {
	var snapshot checkout.Receipt
	_ = json.Unmarshal([]byte(str(row["checkout_snapshot"])), &snapshot)
	items := snapshot.Items
	if len(items) == 0 {
		if row["order_id"] == nil {
			return []map[string]any{}
		}
		order, err := h.CRUD.Repo.Find(r.Context(), "order", row["order_id"])
		if err != nil {
			return []map[string]any{}
		}
		line := checkout.ReceiptItem{ProductID: uintID(order["id_product"]), Quantity: int32(uintID(order["qty"])),
			ProductName: snapshot.ProductName, UnitPrice: snapshot.UnitPrice, Subtotal: snapshot.Subtotal}
		if snapshot.RequestID == "" && line.Quantity > 0 {
			line.Subtotal = int64(uintID(row["total_payment"]))
			line.UnitPrice = line.Subtotal / int64(line.Quantity)
		}
		items = []checkout.ReceiptItem{line}
	}
	products := make([]map[string]any, 0, len(items))
	for _, item := range items {
		product := map[string]any{"id": item.ProductID, "name": item.ProductName, "qty": item.Quantity,
			"price": item.UnitPrice, "subtotal": item.Subtotal}
		if detail || item.ProductName == "" {
			if raw, err := h.CRUD.Repo.Find(r.Context(), "product", item.ProductID); err == nil {
				if item.ProductName == "" {
					product["name"] = raw["name"]
				}
				product["image1"] = h.asset(raw["image1"])
				product["sku_product"] = raw["sku_product"]
				product["brand"] = h.relatedName(r.Context(), "brands", raw["brand_id"])
				product["category"] = h.relatedName(r.Context(), "category", raw["category_id"])
			}
		}
		if item.BasePrice > item.UnitPrice {
			product["price_before"] = item.BasePrice
			product["discount_percent"] = item.DiscountPercent
		}
		products = append(products, product)
	}
	return products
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
	case "transaction":
		result["customer_name"] = h.customerName(ctx, raw)
		result["address_info"] = h.addressSummary(ctx, raw)
		result["product"] = h.transactionProducts(r, raw, detail)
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
