package unit

import (
	"BMS/handlers"

	"github.com/gin-gonic/gin"
)

var router *gin.Engine

func getTestRouter(service *handlers.Service) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.Default()
	handlers.SetupHandler(router, service)
	return router
}
