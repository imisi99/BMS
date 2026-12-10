package handlers

import (
	"net/http"

	"BMS/core"

	"github.com/gin-gonic/gin"
)

type Service struct {
	DB           core.DB
	Notification core.Notification
}

func NewService(db core.DB) *Service {
	return &Service{DB: db}
}

func SetupHandler(router *gin.Engine, service *Service) {
	router.GET("/", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"message": "APP is up and running."})
	})

	router.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	router.POST("/signup", service.AddUser)
	router.POST("/login", service.VerifyUser)

	protectedUserRoutes := router.Group("/api/user")
	protectedAdminRoutes := router.Group("/api/admin")

	protectedUserRoutes.Use(service.Authentication())
	protectedAdminRoutes.Use(service.Authentication())

	protectedUserRoutes.GET("/stops", service.GetStops)
	protectedUserRoutes.GET("/routes", service.GetRoutes)
	protectedUserRoutes.GET("/inbox", service.FetchInbox)
	protectedUserRoutes.GET("/ride", service.GetRide)
	protectedUserRoutes.GET("/find-ride-route", service.FindRideByRoute)
	protectedUserRoutes.GET("/find-ride-stop", service.FindRideByStops)
	protectedUserRoutes.POST("/notify", service.SetRideNotification)
	protectedUserRoutes.PUT("/save-route", service.SaveRoute)
	protectedUserRoutes.PUT("/save-stop", service.SaveStop)
	protectedUserRoutes.DELETE("/rem-route", service.RemoveRoute)
	protectedUserRoutes.DELETE("/rem-stop", service.RemoveStop)
	protectedUserRoutes.DELETE("/del-msg", service.DeleteMsg)

	protectedAdminRoutes.POST("/create-ride", service.CreateRide)
	protectedAdminRoutes.POST("/create-route", service.CreateRoute)
	protectedAdminRoutes.POST("/create-stop", service.CreateStop)
	protectedAdminRoutes.PUT("/update-ride", service.UpdateRide)
	protectedAdminRoutes.PUT("/update-route", service.EditRoute)
	protectedAdminRoutes.PUT("/update-stop", service.EditStop)
	protectedAdminRoutes.DELETE("/del-route", service.DeleteRoute)
	protectedAdminRoutes.DELETE("/del-stop", service.DeleteStop)
}
