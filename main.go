package main

import (
	"log"
	"os"

	"BMS/conn"
	"BMS/core"
	"BMS/handlers"
	"BMS/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// seedAdmin creates an admin user from ADMIN_* env vars when none of
// ADMIN_USERNAME/ADMIN_PASSWORD/ADMIN_EMAIL exist yet. Signup always
// creates regular users, so this is how the first admin is bootstrapped.
func seedAdmin(db *gorm.DB) {
	username := os.Getenv("ADMIN_USERNAME")
	password := os.Getenv("ADMIN_PASSWORD")
	email := os.Getenv("ADMIN_EMAIL")
	if username == "" || password == "" || email == "" {
		return
	}

	var existing model.User
	if err := db.Where("username = ? OR email = ?", username, email).First(&existing).Error; err == nil {
		return
	}

	svc := &handlers.Service{}
	hash, err := svc.HashPassword(password)
	if err != nil {
		log.Println("Failed to hash admin password:", err)
		return
	}

	fullname := os.Getenv("ADMIN_FULLNAME")
	if fullname == "" {
		fullname = username
	}

	admin := model.User{
		FullName: fullname,
		UserName: username,
		Email:    email,
		Password: hash,
		Admin:    true,
	}
	if err := db.Create(&admin).Error; err != nil {
		log.Println("Failed to seed admin user:", err)
		return
	}
	log.Println("Seeded admin user:", username)
}

// @title BMS API
// @version 1.0
// @description Bus Management System API. Passengers browse the catalogue of stops/routes/rides, save favourites, track rides live and subscribe to arrival alerts. Admins manage stops, routes, buses and rides, and push driver telemetry updates.
// @host localhost:8080
// @BasePath /
// @schemes http https
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and the JWT from /login or /signup, e.g. "Bearer eyJhbGciOi..."
func main() {
	if handlers.JWTSecret == "" {
		handlers.JWTSecret = "dev-only-change-me"
		log.Println("WARNING: JWTSecret env var not set; using an insecure development secret")
	}

	db, err := conn.Connect()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	seedAdmin(db)

	service := handlers.NewService(core.NewGormDB(db))

	router := gin.Default()
	handlers.SetupHandler(router, service)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("BMS listening on :" + port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
