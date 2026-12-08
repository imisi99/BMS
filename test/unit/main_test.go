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
	sid1       = ""
	sid2       = ""
	uid        = ""
	roid       = ""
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

	_ = db.SetupJoinTable(&model.User{}, "Stops", &model.UserStop{})
	_ = db.SetupJoinTable(&model.User{}, "Routes", &model.UserRoute{})

	gdb := core.NewGormDB(db)
	return gdb
}

func getTestRouter(service *handlers.Service) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.Default()
	handlers.SetupHandler(router, service)
	return router
}

func superUser(db *core.GormDB) {
	service := &handlers.Service{}
	hashpass, _ := service.HashPassword("Password")

	stop1 := model.Stop{
		Name:      "Stop1",
		Longitude: 56.454,
		Latitude:  54.545,
	}

	stop2 := model.Stop{
		Name:      "Stop2",
		Longitude: 65.475,
		Latitude:  5757.44,
	}

	db.DB.Create(stop1)
	db.DB.Create(stop2)

	route := model.Route{
		Name: "Route1",
	}

	db.DB.Create(route)

	rs1 := model.RouteStop{
		RouteID:  route.ID,
		Position: 1,
		StopID:   stop1.ID,
	}

	rs2 := model.RouteStop{
		RouteID:  route.ID,
		Position: 2,
		StopID:   stop2.ID,
	}

	db.DB.Create(rs1)
	db.DB.Create(rs2)

	_ = db.DB.Model(route).Association("RouteStop").Append(&rs1, &rs2)

	super := model.User{
		FullName: "Isong Imisioluwa",
		UserName: "Knightmare",
		Email:    "isongrichard234@gmail.com",
		Password: hashpass,
	}
}

func Testmain(m *testing.M) {
	code := m.Run()
	os.Exit(code)
}
