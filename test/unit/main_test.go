package unit

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"BMS/core"
	"BMS/handlers"
	"BMS/model"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type Token struct {
	Token string `json:"token"`
}

// captureMailer records password-reset emails instead of sending them.
type captureMailer struct {
	codes map[string]string
	last  string
}

func (m *captureMailer) SendPasswordReset(email, code string) error {
	if m.codes == nil {
		m.codes = make(map[string]string)
	}
	m.codes[email] = code
	m.last = code
	return nil
}

type testEnv struct {
	router     *gin.Engine
	db         *core.GormDB
	mailer     *captureMailer
	adminID    string
	adminToken string
	userID     string
	userToken  string
	stop1ID    string
	stop2ID    string
	stop3ID    string
	routeID    string
	busID      string
}

func (e *testEnv) do(t *testing.T, method, path, token string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf *bytes.Buffer
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		buf = bytes.NewBuffer(b)
	} else {
		buf = &bytes.Buffer{}
	}
	req, _ := http.NewRequest(method, path, buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	e.router.ServeHTTP(w, req)
	return w
}

func decode[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode response %q: %v", w.Body.String(), err)
	}
	return v
}

func setupEnv(t *testing.T) *testEnv {
	t.Helper()
	gin.SetMode(gin.TestMode)

	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared&_foreign_keys=on", strings.ReplaceAll(t.Name(), "/", "_"))
	gdb, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	if err := gdb.SetupJoinTable(&model.User{}, "Stops", &model.UserStop{}); err != nil {
		t.Fatal(err)
	}
	if err := gdb.SetupJoinTable(&model.User{}, "Routes", &model.UserRoute{}); err != nil {
		t.Fatal(err)
	}
	if err := gdb.AutoMigrate(
		&model.User{},
		&model.Bus{},
		&model.Ride{},
		&model.Route{},
		&model.Stop{},
		&model.RouteStop{},
		&model.Messages{},
		&model.RideNotification{},
		&model.PasswordResetOTP{},
	); err != nil {
		t.Fatal(err)
	}

	db := core.NewGormDB(gdb)
	svc := handlers.NewService(db)
	mailer := &captureMailer{codes: make(map[string]string)}
	svc.Mailer = mailer

	stop1 := &model.Stop{Name: "Stop1", Longitude: 3.10, Latitude: 6.10}
	stop2 := &model.Stop{Name: "Stop2", Longitude: 3.20, Latitude: 6.20}
	stop3 := &model.Stop{Name: "Stop3", Longitude: 3.30, Latitude: 6.30}
	route := &model.Route{Name: "Route1"}
	bus := &model.Bus{Capacity: 40, License: "ABC-123"}

	hash, err := svc.HashPassword("Password1")
	if err != nil {
		t.Fatal(err)
	}
	admin := &model.User{FullName: "Admin User", UserName: "admin1", Email: "admin@example.com", Password: hash, Admin: true}
	passenger := &model.User{FullName: "Regular User", UserName: "rider1", Email: "rider@example.com", Password: hash}

	for _, v := range []any{stop1, stop2, stop3, route, bus, admin, passenger} {
		if err := db.DB.Create(v).Error; err != nil {
			t.Fatal(err)
		}
	}

	links := []*model.RouteStop{
		{RouteID: route.ID, Position: 1, StopID: stop1.ID},
		{RouteID: route.ID, Position: 2, StopID: stop2.ID},
		{RouteID: route.ID, Position: 3, StopID: stop3.ID},
	}
	if err := db.DB.Create(&links).Error; err != nil {
		t.Fatal(err)
	}

	adminToken, err := svc.GenerateJWT(admin.ID, "login", true, time.Hour*24)
	if err != nil {
		t.Fatal(err)
	}
	userToken, err := svc.GenerateJWT(passenger.ID, "login", false, time.Hour*24)
	if err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	handlers.SetupHandler(router, svc)

	return &testEnv{
		router:     router,
		db:         db,
		mailer:     mailer,
		adminID:    admin.ID,
		adminToken: adminToken,
		userID:     passenger.ID,
		userToken:  userToken,
		stop1ID:    stop1.ID,
		stop2ID:    stop2.ID,
		stop3ID:    stop3.ID,
		routeID:    route.ID,
		busID:      bus.ID,
	}
}

func TestMain(m *testing.M) {
	os.Exit(m.Run())
}
