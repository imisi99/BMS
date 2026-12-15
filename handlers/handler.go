package handlers

import (
	"net/http"
	"os"

	"BMS/core"
	_ "BMS/docs"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// corsMiddleware allows browser clients (the web app) on other origins to
// call the API. Origin defaults to "*" (the API uses Bearer tokens, not
// cookies) and can be restricted with the CORS_ORIGIN env var.
func corsMiddleware() gin.HandlerFunc {
	origin := os.Getenv("CORS_ORIGIN")
	if origin == "" {
		origin = "*"
	}
	return func(ctx *gin.Context) {
		ctx.Header("Access-Control-Allow-Origin", origin)
		ctx.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		ctx.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization")
		if ctx.Request.Method == http.MethodOptions {
			ctx.AbortWithStatus(http.StatusNoContent)
			return
		}
		ctx.Next()
	}
}

type Service struct {
	DB           core.DB
	Notification core.Notification
	Mailer       core.Mailer
	Cache        core.Cache
}

func NewService(db core.DB) *Service {
	return &Service{DB: db, Notification: &core.Notify{DB: db}, Mailer: core.NewMailerFromEnv(), Cache: core.NewCacheFromEnv()}
}

// @Summary API root
// @Description Liveness banner confirming the API is up.
// @Tags Meta
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router / [get]
func rootHandler(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"message": "APP is up and running."})
}

// @Summary Health check
// @Description Returns ok when the API is serving requests.
// @Tags Meta
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /health [get]
func healthHandler(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func SetupHandler(router *gin.Engine, service *Service) {
	router.Use(corsMiddleware())

	router.GET("/", rootHandler)
	router.GET("/health", healthHandler)

	// Swagger UI (spec generated from the handler annotations by swag).
	// Disable with DISABLE_SWAGGER=1.
	if os.Getenv("DISABLE_SWAGGER") == "" {
		router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	router.POST("/signup", service.AddUser)
	router.POST("/login", service.VerifyUser)
	router.POST("/forgot-password", service.RequestPasswordReset)
	router.POST("/verify-reset-otp", service.VerifyResetOTP)
	router.POST("/reset-password", service.ResetPassword)

	protectedUserRoutes := router.Group("/api/user")
	protectedAdminRoutes := router.Group("/api/admin")

	protectedUserRoutes.Use(service.Authentication())
	protectedAdminRoutes.Use(service.Authentication())

	// Saved (favourited) routes/stops for the current user.
	protectedUserRoutes.GET("/stops", service.GetStops)
	protectedUserRoutes.GET("/routes", service.GetRoutes)
	protectedUserRoutes.GET("/inbox", service.FetchInbox)

	// Catalogue: everything a user can browse/discover.
	protectedUserRoutes.GET("/catalog/stops", service.ListStops)
	protectedUserRoutes.GET("/catalog/routes", service.ListRoutes)
	protectedUserRoutes.GET("/catalog/route", service.GetRouteDetails)
	protectedUserRoutes.GET("/catalog/rides", service.ListRides)
	protectedUserRoutes.GET("/catalog/buses", service.ListBuses)

	// Ride lookup/tracking. GET endpoints take query parameters.
	protectedUserRoutes.GET("/ride", service.GetRide)
	protectedUserRoutes.GET("/find-ride-route", service.FindRideByRoute)
	protectedUserRoutes.GET("/find-ride-stop", service.FindRideByStops)

	protectedUserRoutes.POST("/notify", service.SetRideNotification)
	protectedUserRoutes.DELETE("/notify", service.CancelRideNotification)

	protectedUserRoutes.PUT("/save-route", service.SaveRoute)
	protectedUserRoutes.PUT("/save-stop", service.SaveStop)
	protectedUserRoutes.DELETE("/rem-route", service.RemoveRoute)
	protectedUserRoutes.DELETE("/rem-stop", service.RemoveStop)
	protectedUserRoutes.DELETE("/del-msg", service.DeleteMsg)

	protectedAdminRoutes.POST("/create-admin", service.CreateAdmin)
	protectedAdminRoutes.DELETE("/del-admin", service.DeleteAdmin)
	protectedAdminRoutes.POST("/create-bus", service.CreateBus)
	protectedAdminRoutes.DELETE("/del-bus", service.DeleteBus)
	protectedAdminRoutes.POST("/create-ride", service.CreateRide)
	protectedAdminRoutes.POST("/create-route", service.CreateRoute)
	protectedAdminRoutes.POST("/create-stop", service.CreateStop)
	protectedAdminRoutes.PUT("/update-ride", service.UpdateRide)
	protectedAdminRoutes.PUT("/update-route", service.EditRoute)
	protectedAdminRoutes.PUT("/update-stop", service.EditStop)
	protectedAdminRoutes.DELETE("/del-route", service.DeleteRoute)
	protectedAdminRoutes.DELETE("/del-stop", service.DeleteStop)
}
