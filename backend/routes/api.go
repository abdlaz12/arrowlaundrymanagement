package routes

import (
	"arrow-backend/controllers"
	"arrow-backend/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	api := r.Group("/api")

	// --- Rute Publik: Autentikasi (tidak butuh token) ---
	auth := api.Group("/auth")
	{
		auth.POST("/register", controllers.Register)
		auth.POST("/login", controllers.Login)
	}

	// --- Rute Publik: Read-Only (GET tidak butuh token) ---
	api.GET("/laundries", controllers.GetLaundries)
	api.GET("/laundries/:laundry_id/services", controllers.GetServicesByLaundry)

	// --- Rute Terproteksi: Butuh JWT yang valid ---
	protected := api.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{
		// Laundry: Create, Update & Delete
		protected.POST("/laundries", controllers.CreateLaundry)
		protected.PUT("/laundries/:id", controllers.UpdateLaundry)
		protected.DELETE("/laundries/:id", controllers.DeleteLaundry)

		// Service: Create & Delete
		protected.POST("/services", controllers.CreateService)
		protected.DELETE("/services/:id", controllers.DeleteService)
	}
}
