package unit

import (
	"os"
	"testing"

	"BMS/core"
	"BMS/handlers"
	"BMS/model"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	router     *gin.Engine
	adminToken = ""
)

func getTestDB() *core.GormDB {
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})

	_ = db.AutoMigrate(
		&model.User{},
		&model.Bus{},
		&model.Ride{},
		&model.Route{},
		&model.Stop{},
		&model.RouteStop{},
		&model.Messages{},
	)
	gdb := core.NewGormDB(db)
	return gdb
}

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
