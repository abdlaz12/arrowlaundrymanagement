package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// DB adalah variabel global agar bisa digunakan di file/folder lain
var DB *gorm.DB

func ConnectDatabase() {
	// Membaca file .env
	err := godotenv.Load()
	if err != nil {
		log.Println("Peringatan: File .env tidak ditemukan, menggunakan env sistem")
	}

	// Mengambil string koneksi database dari file .env
	dsn := os.Getenv("DB_DSN")
	
	// Membuka koneksi menggunakan GORM
	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Gagal terhubung ke database:", err)
	}

	DB = database
	log.Println("Koneksi ke database PostgreSQL berhasil!")
}