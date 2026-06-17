package controllers

import (
	"net/http"
	"arrow-backend/config"
	"arrow-backend/models"
	"github.com/gin-gonic/gin"
)

// GET /api/laundries (Untuk Sisi User Biasa)
func GetLaundries(c *gin.Context) {
	var laundries []models.Laundry
	
	// Preload("Services") berfungsi untuk otomatis melakukan 'JOIN' ke tabel service
	// Kita hanya mengambil laundry yang statusnya aktif (is_active = true)
	err := config.DB.Preload("Services").Where("is_active = ?", true).Find(&laundries).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data laundry"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": laundries})
}

// POST /api/laundries (Untuk Sisi Admin Tambah Data)
func CreateLaundry(c *gin.Context) {
	var input models.Laundry
	
	// Validasi input JSON yang dikirim oleh frontend
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Simpan ke database Railway
	if err := config.DB.Create(&input).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menambahkan data laundry"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Data laundry berhasil ditambahkan",
		"data":    input,
	})
}

// PUT /api/laundries/:id (Untuk Sisi Admin Mengubah Data)
func UpdateLaundry(c *gin.Context) {
	id := c.Param("id")
	var laundry models.Laundry

	// Cek apakah data laundry dengan ID tersebut ada di database
	if err := config.DB.First(&laundry, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data laundry tidak ditemukan"})
		return
	}

	var input models.Laundry
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Lakukan update pada kolom profil saja
	config.DB.Model(&laundry).Updates(models.Laundry{
		Name:     input.Name,
		Address:  input.Address,
		ImageURL: input.ImageURL,
		IsActive: input.IsActive,
	})

	c.JSON(http.StatusOK, gin.H{
		"message": "Data laundry berhasil diperbarui",
		"data":    laundry,
	})
}

// DELETE /api/laundries/:id (Soft Delete — kolom deleted_at diisi, data tidak benar-benar hilang)
func DeleteLaundry(c *gin.Context) {
	id := c.Param("id")
	var laundry models.Laundry

	// Cek apakah laundry dengan ID tersebut ada (dan belum dihapus sebelumnya)
	if err := config.DB.First(&laundry, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data laundry tidak ditemukan"})
		return
	}

	// GORM Soft Delete: mengisi kolom deleted_at, bukan menghapus row secara fisik
	if err := config.DB.Delete(&laundry).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus data laundry"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Data laundry berhasil dihapus",
	})
}