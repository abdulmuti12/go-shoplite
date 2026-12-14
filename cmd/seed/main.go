package main

import (
	"fmt"
	"github.com/theluxuryasia/api-backend-lap-go/internal/application/identity"
	"github.com/theluxuryasia/api-backend-lap-go/internal/platform/config"
	"github.com/theluxuryasia/api-backend-lap-go/internal/platform/database"
	"gorm.io/gorm"
	"log"
	"os"
	"strings"
)

func main() {
	cfg, e := config.Load()
	if e != nil {
		log.Fatal(e)
	}
	password := os.Getenv("SEED_ADMIN_PASSWORD")
	if len(password) < 12 {
		log.Fatal("set SEED_ADMIN_PASSWORD to at least 12 characters")
	}
	email := os.Getenv("SEED_ADMIN_EMAIL")
	if email == "" {
		email = "admin@example.com"
	}
	name := os.Getenv("SEED_ADMIN_NAME")
	if name == "" {
		name = "Admin Satu"
	}
	db, e := database.Open(cfg.DSN)
	if e != nil {
		log.Fatal(e)
	}
	e = db.Transaction(func(tx *gorm.DB) error {
		roles := map[string]uint64{}
		for _, n := range []string{"Super Admin", "Editor"} {
			if e := tx.Exec("INSERT INTO roles (name,created_at,updated_at) VALUES (?,NOW(),NOW()) ON DUPLICATE KEY UPDATE name=VALUES(name)", n).Error; e != nil {
				return e
			}
			var r struct{ ID uint64 }
			if e := tx.Table("roles").Where("name=?", n).Take(&r).Error; e != nil {
				return e
			}
			roles[n] = r.ID
		}
		items := [][3]string{
			{"Dashboard", "Dashboard", "dashboard"}, {"Admin", "admins", "dashboard/admin"}, {"Product", "products", "dashboard/product"},
			{"Settings", "accounts", "dashboard/account"}, {"Role Management", "roles", "dashboard/role"},
			{"Category", "categories", "dashboard/category"}, {"Brand", "brands", "dashboard/brand"},
			{"Campaign ", "campaigns", "dashboard/campaign"}, {"Press", "press-releases", "dashboard/press-release"},
			{"Promotion", "promotions", "dashboard/promotion"}, {"Customer", "customers", "dashboard/customers"},
			{"Contact Us", "contact-us", "dashboard/contact-us"}, {"Logo Management", "logoes", "dashboard/logo"},
			{"Material", "material", "dashboard/material"}, {"Project ", "projects", "dashboard/project"},
			{"Transaction", "transaction", "dashboard/transaction"},
		}
		menuIDs := []uint64{}
		var dashboardID uint64
		for _, m := range items {
			var menu struct{ ID uint64 }
			e := tx.Table("menus").Where("route=?", m[1]).Take(&menu).Error
			if e == gorm.ErrRecordNotFound {
				if e = tx.Exec("INSERT INTO menus (name,route,url,created_at,updated_at) VALUES (?,?,?,NOW(),NOW())", m[0], m[1], m[2]).Error; e != nil {
					return e
				}
				if e = tx.Table("menus").Where("route=?", m[1]).Take(&menu).Error; e != nil {
					return e
				}
			} else if e != nil {
				return e
			}
			menuIDs = append(menuIDs, menu.ID)
			if m[1] == "Dashboard" {
				dashboardID = menu.ID
			}
		}
		for _, id := range menuIDs {
			if e := tx.Exec("INSERT IGNORE INTO role_menu (role_id,menu_id) VALUES (?,?)", roles["Super Admin"], id).Error; e != nil {
				return e
			}
		}
		if e := tx.Exec("INSERT IGNORE INTO role_menu (role_id,menu_id) VALUES (?,?)", roles["Editor"], dashboardID).Error; e != nil {
			return e
		}
		var a struct{ ID uint64 }
		e := tx.Table("admins").Where("email=?", email).Take(&a).Error
		if e == gorm.ErrRecordNotFound {
			hash, he := identity.Hash(password)
			if he != nil {
				return he
			}
			if e = tx.Exec("INSERT INTO admins (name,email,password,status,created_at,updated_at) VALUES (?,?,?,?,NOW(),NOW())", name, strings.ToLower(email), hash, "Active").Error; e != nil {
				return e
			}
			if e = tx.Table("admins").Where("email=?", email).Take(&a).Error; e != nil {
				return e
			}
		} else if e != nil {
			return e
		}
		// Existing admin password is NOT overwritten by subsequent seed runs.
		return tx.Exec("INSERT IGNORE INTO admin_role (admin_id,role_id) VALUES (?,?)", a.ID, roles["Super Admin"]).Error
	})
	if e != nil {
		log.Fatal(e)
	}
	fmt.Println("Seeded roles, menus, and admin:", email, "(password not displayed)")
}
