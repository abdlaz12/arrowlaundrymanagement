package models

import "gorm.io/gorm"

type Service struct {
	ID          string         `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	LaundryID   string         `gorm:"type:uuid;not null" json:"laundry_id"`           // Foreign Key
	ServiceName string         `gorm:"not null" json:"service_name"`                   // Contoh: Cuci Sepatu, Cuci Kiloan
	Price       int            `gorm:"not null" json:"price"`
	Unit        string         `gorm:"not null" json:"unit"`                           // Contoh: kg, pasang, pcs
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at"`                        // Soft Delete bawaan GORM
}