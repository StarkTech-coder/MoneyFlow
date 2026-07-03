package main

import (
	"MoneyFlow/internal/database"
	"MoneyFlow/internal/delivery"
	"MoneyFlow/internal/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Veritabanını başlat
	database.ConnectDB()
	database.InitSchema() // Tabloları oluştur

	r := gin.Default()

	// 2. Giriş Rotaları (Herkes erişebilir)
	r.POST("/register", delivery.Register)
	r.POST("/login", delivery.Login)

	// 3. Korumalı Rotalar (Middleware ile kilitlendi)
	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{
		// Gelir Rotaları
		protected.POST("/income", delivery.CreateIncome)
		protected.GET("/income", delivery.GetIncome)
		protected.DELETE("/income/:id", delivery.DeleteIncome)
		protected.PUT("/income/:id", delivery.PutIncome)

		// Gider Rotaları
		protected.POST("/expense", delivery.CreateExpense)
		protected.GET("/expense", delivery.GetExpense)
		protected.DELETE("/expense/:id", delivery.DeleteExpense)
		protected.PUT("/expense/:id", delivery.PutExpense)

		// Rapor Rotası (Korumalı)
		protected.GET("/report", delivery.GetReport)
	}

	r.Run(":8080")
}