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

var router *gin.Engine

type seed struct {
	RouteID, Stop1ID, Stop2ID, AdminID string
}

func getTestDB(t *testing.T) *core.GormDB {
	t.Helper()
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})

	if err := db.SetupJoinTable(&model.User{}, "Stops", &model.UserStop{}); err != nil {
		t.Fatal(err)
	}
	if err := db.SetupJoinTable(&model.User{}, "Routes", &model.UserRoute{}); err != nil {
		t.Fatal(err)
	}

	if err := db.AutoMigrate(
		&model.User{},
		&model.Bus{},
		&model.Ride{},
		&model.Route{},
		&model.Stop{},
		&model.RouteStop{},
		&model.Messages{},
	); err != nil {
		t.Fatal(err)
	}

	return core.NewGormDB(db)
}

func seedData(t *testing.T, db *core.GormDB) seed {
	t.Helper()
	svc := &handlers.Service{}
	hash, err := svc.HashPassword("Password")
	if err != nil {
		t.Fatal(err)
	}

	stop1 := &model.Stop{Name: "Stop1", Longitude: 56.454, Latitude: 54.545}
	stop2 := &model.Stop{Name: "Stop2", Longitude: 65.475, Latitude: 57.44}
	route := &model.Route{Name: "Route1"}
	admin := &model.User{
		FullName: "Isong Imisioluwa", UserName: "Knightmare",
		Email: "isongrichard234@gmail.com", Password: hash, Admin: true,
	}

	for _, v := range []any{stop1, stop2, route, admin} {
		if err := db.DB.Create(v).Error; err != nil {
			t.Fatal(err)
		}
	}

	rs := []*model.RouteStop{
		{RouteID: route.ID, Position: 1, StopID: stop1.ID},
		{RouteID: route.ID, Position: 2, StopID: stop2.ID},
	}
	if err := db.DB.Create(&rs).Error; err != nil {
		t.Fatal(err)
	}

	return seed{route.ID, stop1.ID, stop2.ID, admin.ID}
}

func getTestRouter(service *handlers.Service) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.Default()
	handlers.SetupHandler(router, service)
	return router
}

func TestMain(m *testing.M) {
	code := m.Run()
	os.Exit(code)
}
