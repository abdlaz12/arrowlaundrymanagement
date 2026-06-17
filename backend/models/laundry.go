package models

import "gorm.io/gorm"

type Laundry struct {
	ID        string         `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	Name      string         `gorm:"not null" json:"name"`
	Address   string         `gorm:"type:text" json:"address"`
	ImageURL  string         `json:"image_url"`
	IsActive  bool           `gorm:"default:true" json:"is_active"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at"` // Soft Delete bawaan GORM
	Services  []Service      `gorm:"foreignKey:LaundryID" json:"services"` // Relasi One-to-Many
}