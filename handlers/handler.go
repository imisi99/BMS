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

func SetupHandler(router *gin.Engine, service *Service) {
	router.GET("/", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"message": "APP is up and running."})
	})
}
