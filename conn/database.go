// Package conn opens the production database and prepares its schema.
package conn

import (
	"os"

	"BMS/model"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// Connect opens the SQLite database at DB_PATH (default "bms.db"), sets up
// the user save join tables, and migrates all models.
func Connect() (*gorm.DB, error) {
	path := os.Getenv("DB_PATH")
	if path == "" {
		path = "bms.db"
	}

	db, err := gorm.Open(sqlite.Open(path+"?_foreign_keys=on"), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	if err := db.SetupJoinTable(&model.User{}, "Stops", &model.UserStop{}); err != nil {
		return nil, err
	}
	if err := db.SetupJoinTable(&model.User{}, "Routes", &model.UserRoute{}); err != nil {
		return nil, err
	}

	if err := db.AutoMigrate(
		&model.User{},
		&model.Bus{},
		&model.Ride{},
		&model.Route{},
		&model.Stop{},
		&model.RouteStop{},
		&model.Messages{},
		&model.RideNotification{},
		&model.PasswordResetOTP{},
		&model.UserStop{},
		&model.UserRoute{},
	); err != nil {
		return nil, err
	}

	return db, nil
}
