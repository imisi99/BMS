package unit

import (
	"os"
	"testing"

	"BMS/handlers"

	"github.com/gin-gonic/gin"
)

var (
	router     *gin.Engine
	adminToken = ""
)

func getTestRouter(service *handlers.Service) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.Default()
	handlers.SetupHandler(router, service)
	return router
}

func Testmain(m *testing.M) {
	code := m.Run()
	os.Exit(code)
}
