package main

import (
	"log"
	"os"

	"arrow-backend/config"
	"arrow-backend/models"
	"arrow-backend/routes"
	
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Jalankan koneksi database
	config.ConnectDatabase()

	// 2. Auto Migration (GORM akan otomatis membuat tabel di Railway)
	log.Println("Menjalankan Auto Migration...")
	err := config.DB.AutoMigrate(
		&models.User{},
		&models.Laundry{},
		&models.Service{},
	)
	if err != nil {
		log.Fatal("Gagal melakukan migrasi database:", err)
	}
	log.Println("Migrasi database berhasil! Tabel telah terbuat di Railway.")

	// 3. Inisialisasi Gin Router
	r := gin.Default()

	// 4. Aktifkan CORS agar Frontend Vue bisa mengakses API ini nanti
	r.Use(cors.Default())

	// 5. Setup Rute API dari folder routes (INI BARIS YANG DITAMBAHKAN)
	routes.SetupRoutes(r)

	// 6. Route Testing Dasar
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Halo! API Arrow Laundry sudah aktif dan berjalan.",
		})
	})

	// 7. Jalankan Server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server Arrow berjalan di port %s", port)
	r.Run(":" + port)
}