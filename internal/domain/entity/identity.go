package entity

import "time"

type Admin struct {
	ID        uint64     `gorm:"primaryKey" json:"id"`
	Name      string     `json:"name"`
	Email     string     `json:"email"`
	Password  string     `json:"-"`
	Status    *string    `json:"status"`
	LastLogin *time.Time `gorm:"column:last_login" json:"last_login"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
	Roles     []Role     `gorm:"many2many:admin_role;" json:"roles,omitempty"`
}
type Role struct {
	ID        uint64     `gorm:"primaryKey" json:"id"`
	Name      string     `json:"name"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
	Menus     []Menu     `gorm:"many2many:role_menu;" json:"menus,omitempty"`
}
type Menu struct {
	ID        uint64     `gorm:"primaryKey" json:"id"`
	Name      string     `json:"name"`
	Route     *string    `json:"route"`
	URL       *string    `json:"url"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}
type Customer struct {
	ID              uint64     `gorm:"primaryKey" json:"id"`
	Name            string     `json:"name"`
	FullName        string     `json:"full_name"`
	Email           string     `json:"email"`
	PhoneNumber     string     `json:"phone_number"`
	Password        string     `json:"-"`
	Status          *string    `json:"status"`
	Provider        *string    `json:"provider"`
	ProviderID      *string    `json:"provider_id"`
	Avatar          *string    `json:"avatar"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
}
