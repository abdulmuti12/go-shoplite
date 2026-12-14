package entity

// SearchColumns lists the per-table columns the generic "search all fields"
// box may match against. Restricting the set (and keeping it a static allowlist)
// means a full-text-style search never scans unrelated or secret columns.
func SearchColumns() map[string][]string {
	return map[string][]string{
		"admins":         {"name", "email"},
		"customers":      {"name", "full_name", "email", "phone_number"},
		"product":        {"name", "sku_product", "description"},
		"brands":         {"name", "description"},
		"category":       {"name"},
		"order":          {"order_code"},
		"transaction":    {"transaction_code", "note"},
		"promotions":     {"name", "description"},
		"made":           {"name"},
		"press_releases": {"name"},
		"projects":       {"name", "architect", "location"},
		"catalogs":       {"name"},
		"banner":         {"name"},
		"roles":          {"name"},
		"contact_us":     {"name", "email", "phone_number"},
	}
}

// AllowedColumns is the domain allowlist of persisted fields, derived from the Laravel schema.
// No user-supplied table or column names are ever interpolated into SQL.
func AllowedColumns() map[string]map[string]bool {
	return map[string]map[string]bool{
		"admins":             {"id": true, "name": true, "email": true, "password": true, "created_at": true, "updated_at": true, "status": true, "last_login": true, "remember_token": true},
		"roles":              {"id": true, "name": true, "created_at": true, "updated_at": true},
		"menus":              {"id": true, "name": true, "route": true, "created_at": true, "updated_at": true, "url": true},
		"role_menu":          {"role_id": true, "menu_id": true},
		"admin_role":         {"admin_id": true, "role_id": true},
		"customers":          {"id": true, "name": true, "full_name": true, "email": true, "phone_number": true, "password": true, "status": true, "time": true, "created_at": true, "updated_at": true, "email_verified_at": true, "provider": true, "provider_id": true, "avatar": true},
		"product":            {"id": true, "name": true, "brand_id": true, "category_id": true, "description": true, "stock": true, "price": true, "discount_percent": true, "stock_type": true, "color": true, "image1": true, "image2": true, "image3": true, "image4": true, "image5": true, "created_at": true, "updated_at": true, "made_id": true, "size": true, "image6": true, "sku_product": true, "product_type": true, "status": true, "dimention": true, "category_product": true},
		"brands":             {"id": true, "name": true, "description": true, "image": true, "note": true, "country_of_origin": true, "created_at": true, "updated_at": true, "link": true},
		"category":           {"id": true, "name": true, "description": true, "image": true, "note": true, "created_at": true, "updated_at": true},
		"addresses":          {"id": true, "user_id": true, "phone": true, "province": true, "city": true, "district": true, "postal_code": true, "address_line": true, "address_detail": true, "created_at": true, "updated_at": true, "province_id": true, "province_name": true, "city_id": true, "city_name": true, "district_id": true, "district_name": true, "subdistrict_id": true, "subdistrict_name": true, "is_default": true, "recipient_name": true},
		"reg_provinces":      {"id": true, "name": true},
		"reg_regencies":      {"id": true, "province_id": true, "name": true},
		"reg_districs":       {"id": true, "regency_id": true, "created_at": true, "updated_at": true, "name": true},
		"reg_villages":       {"id": true, "district_id": true, "name": true},
		"banner":             {"id": true, "name": true, "description": true, "note": true, "type": true, "file": true, "file2": true, "file3": true, "file4": true, "created_at": true, "updated_at": true, "file5": true, "file6": true, "file7": true, "note2": true, "note3": true, "note4": true, "note5": true, "status": true, "title": true, "title2": true, "title3": true, "title4": true, "title5": true},
		"tbl_kodepos":        {"id": true, "kelurahan": true, "kecamatan": true, "kabupaten": true, "provinsi": true, "kodepos": true, "created_at": true, "updated_at": true},
		"order":              {"id": true, "order_code": true, "id_product": true, "qty": true, "status": true, "customer_id": true, "description": true, "created_at": true, "updated_at": true},
		"transaction":        {"id": true, "transaction_code": true, "order_id": true, "total_payment": true, "status": true, "payment_status": true, "note": true, "address_id": true, "created_at": true, "updated_at": true},
		"promotions":         {"id": true, "name": true, "description": true, "note": true, "type": true, "file": true, "file2": true, "file3": true, "file4": true, "file5": true, "created_at": true, "updated_at": true, "brand_id": true, "status": true},
		"made":               {"id": true, "name": true, "description": true, "file": true, "created_at": true, "updated_at": true},
		"press_releases":     {"id": true, "name": true, "description": true, "type": true, "status": true, "file": true, "file2": true, "file3": true, "file4": true, "file5": true, "press_release_date": true, "created_at": true, "updated_at": true, "brand_id": true, "position": true},
		"projects":           {"id": true, "name": true, "description": true, "note": true, "type": true, "file": true, "file2": true, "file3": true, "file4": true, "file5": true, "file6": true, "file7": true, "file8": true, "file9": true, "file10": true, "created_at": true, "updated_at": true, "category": true, "architect": true, "location": true, "photo_created": true, "brand_id": true, "designer": true, "status": true, "project_time": true, "select": true},
		"catalogs":           {"id": true, "name": true, "description": true, "type": true, "file": true, "created_at": true, "updated_at": true, "brand_id": true, "cover": true},
		"contact_us":         {"id": true, "name": true, "email": true, "phone_number": true, "description": true, "created_at": true, "updated_at": true},
		"color_product":      {"id": true, "product_id": true, "color_name": true, "created_at": true, "updated_at": true},
		"email_subscribers":  {"id": true, "email": true, "created_at": true, "updated_at": true},
		"logos":              {"id": true, "description": true, "image": true, "created_at": true, "updated_at": true, "is_active": true},
		"master_province":    {"prov_id": true, "prov_name": true},
		"master_city":        {"city_id": true, "city_name": true, "prov_id": true},
		"master_district":    {"dis_id": true, "dis_name": true, "city_id": true},
		"master_subdistrict": {"subdis_id": true, "subdis_name": true, "dis_id": true},
		"master_postal_code": {"postal_id": true, "subdis_id": true, "dis_id": true, "city_id": true, "prov_id": true, "postal_code": true},
		"product_made":       {"id": true, "product_id": true, "made_id": true, "created_at": true, "updated_at": true},
	}
}
