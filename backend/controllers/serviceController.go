package controllers

import (
	"arrow-backend/config"
	"arrow-backend/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// 1. POST /api/services (Menambahkan layanan baru ke laundry tertentu)
func CreateService(c *gin.Context) {
	var input models.Service
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Simpan ke Supabase via GORM
	if err := config.DB.Create(&input).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menambahkan layanan ke database"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"data":    input,
		"message": "Layanan laundry berhasil ditambahkan",
	})
}

// 2. GET /api/laundries/:laundry_id/services (Mengambil semua layanan milik satu cabang laundry)
func GetServicesByLaundry(c *gin.Context) {
	laundryID := c.Param("laundry_id")
	var services []models.Service

	// Mencari data layanan yang laundry_id-nya cocok
	if err := config.DB.Where("laundry_id = ?", laundryID).Find(&services).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data layanan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": services,
	})
}

// 3. DELETE /api/services/:id (Soft Delete — kolom deleted_at diisi, data tidak terhapus permanen)
func DeleteService(c *gin.Context) {
	id := c.Param("id")
	var service models.Service

	// Cek apakah service dengan ID tersebut ada (dan belum dihapus sebelumnya)
	if err := config.DB.First(&service, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data layanan tidak ditemukan"})
		return
	}

	// GORM Soft Delete: mengisi kolom deleted_at, bukan menghapus row secara fisik
	if err := config.DB.Delete(&service).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus data layanan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Data layanan berhasil dihapus",
	})
}