package core

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"os"
	"sort"
	"strings"

	"BMS/model"

	"gorm.io/gorm"
)

type DB interface {
	AddUser(user *model.User) error
	VerifyUser(user *model.User, username string) error
	FetchUser(uid string, user *model.User) error
	FetchInbox(uid string, user *model.User) error
	DeleteUser(uid string) error
	CountAdmins() (int64, error)
	UpdateUserPassword(uid, hashedPassword string) error

	CreatePasswordResetOTP(otp *model.PasswordResetOTP) error
	FetchLatestPasswordResetOTP(uid string, otp *model.PasswordResetOTP) error
	FetchPasswordResetOTPByID(id string, otp *model.PasswordResetOTP) error
	UpdatePasswordResetOTP(id string, updates map[string]any) error

	AddStop(stop *model.Stop) error
	EditStop(sid, name string, long, lat float64) error
	DeleteStop(sid string) error
	FetchStop(sid string, stop *model.Stop) error

	AddRoute(route *model.Route, stops []string) error
	EditRoute(rid, name string, stops []string) error
	DeleteRoute(rid string) error
	FetchRoute(rid string, route *model.Route) error

	GetAllStops(stops *[]model.Stop) error
	GetAllRoutes(routes *[]model.Route) error
	GetAllRides(rides *[]model.Ride) error
	GetAllBuses(buses *[]model.Bus) error

	GetRoutes(uid string, user *model.User) error
	GetStops(uid string, user *model.User) error
	SaveRoute(uid, rid string) error
	SaveStop(uid, sid string) error
	RemoveRoute(uid, rid string) error
	RemoveStop(uid, sid string) error

	AddRide(ride *model.Ride) error
	UpdateRide(rid string, cap int, long, lat float64, nextStopID string) error
	GetRide(rid string, ride *model.Ride) error
	FindRideByRoute(rid string, rides *[]model.Ride) error
	FindRideByStops(start, stop string, rides *[]model.Ride) error

	DeleteMsg(uid, mid string) error
	VerifyRideNotify(rid string) error
	AddRideNotification(sub *model.RideNotification) error
	CancelRideNotification(uid, rid, sid string) error
	GetRideNotifications(rid string, subs *[]model.RideNotification) error
	MarkRideNotificationNotified(id string) error

	ViewStopUsers(sid string) ([]string, error)
	ViewRouteUsers(rid string) ([]string, error)
	SendMessages(users []string, msg string) error

	AddBus(bus *model.Bus) error
	DeleteBus(bid string) error
}

type GormDB struct {
	DB *gorm.DB
}

func NewGormDB(db *gorm.DB) *GormDB {
	return &GormDB{DB: db}
}

// isForeignKeyViolation reports whether err is a foreign-key constraint
// failure (GORM translates some drivers; SQLite surfaces the raw message).
func isForeignKeyViolation(err error) bool {
	return errors.Is(err, gorm.ErrForeignKeyViolated) ||
		strings.Contains(strings.ToLower(err.Error()), "foreign key")
}

func serverErr(op string, err error) error {
	log.Println("[GormDB] Failed to " + op + " -> " + err.Error())
	return &CustomError{Code: http.StatusInternalServerError, Message: "server error."}
}

func (db *GormDB) AddUser(user *model.User) error {
	if err := db.DB.Create(user).Error; err != nil {
		return serverErr("create user", err)
	}
	return nil
}

func (db *GormDB) VerifyUser(user *model.User, username string) error {
	if err := db.DB.Where("username = ? OR email = ?", username, username).First(user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &CustomError{Code: http.StatusNotFound, Message: "Invalid username or password"}
		}
		return serverErr("verify user", err)
	}
	return nil
}

func (db *GormDB) FetchUser(uid string, user *model.User) error {
	if err := db.DB.Where("id = ?", uid).First(user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &CustomError{Code: http.StatusNotFound, Message: "User not found."}
		}
		return serverErr("fetch user", err)
	}
	return nil
}

func (db *GormDB) AddStop(stop *model.Stop) error {
	if err := db.DB.Create(stop).Error; err != nil {
		return serverErr("create stop", err)
	}
	return nil
}

func (db *GormDB) EditStop(sid, name string, long, lat float64) error {
	res := db.DB.Model(&model.Stop{}).Where("id = ?", sid).Updates(map[string]any{
		"latitude": lat, "longitude": long, "name": name,
	})
	if res.Error != nil {
		return serverErr("update stop", res.Error)
	}
	if res.RowsAffected == 0 {
		return &CustomError{Code: http.StatusNotFound, Message: "Stop not found."}
	}
	return nil
}

func (db *GormDB) DeleteStop(sid string) error {
	res := db.DB.Delete(&model.Stop{GormModel: model.GormModel{ID: sid}})
	if res.Error != nil {
		return serverErr("delete stop", res.Error)
	}
	if res.RowsAffected == 0 {
		return &CustomError{Code: http.StatusNotFound, Message: "Stop not found."}
	}
	return nil
}

func (db *GormDB) FetchStop(sid string, stop *model.Stop) error {
	if err := db.DB.Where("id = ?", sid).First(stop).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &CustomError{Code: http.StatusNotFound, Message: "Stop not found."}
		}
		return serverErr("fetch stop", err)
	}
	return nil
}

func (db *GormDB) AddRoute(route *model.Route, stops []string) error {
	if err := db.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit("Stops").Create(route).Error; err != nil {
			return err
		}

		links := make([]model.RouteStop, len(stops))
		for i, sid := range stops {
			links[i] = model.RouteStop{
				RouteID:  route.ID,
				Position: i + 1,
				StopID:   sid,
			}
		}

		if err := tx.Omit("Stop").Create(&links).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		if isForeignKeyViolation(err) {
			return &CustomError{Code: http.StatusBadRequest, Message: "One or more stops do not exist"}
		}
		return serverErr("create route", err)
	}
	return nil
}

func (db *GormDB) EditRoute(rid, name string, stops []string) error {
	if err := db.DB.Transaction(func(tx *gorm.DB) error {
		var route model.Route
		if err := tx.Preload("Stops").Where("id = ?", rid).First(&route).Error; err != nil {
			return err
		}

		if name != "" {
			if err := tx.Model(&route).Update("name", name).Error; err != nil {
				return err
			}
		}

		if err := tx.Delete(route.Stops).Error; err != nil {
			return err
		}

		links := make([]model.RouteStop, len(stops))
		for i, sid := range stops {
			links[i] = model.RouteStop{
				RouteID:  rid,
				Position: i + 1,
				StopID:   sid,
			}
		}

		if err := tx.Omit("Stop").Create(&links).Error; err != nil {
			return err
		}

		return nil
	}); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &CustomError{Code: http.StatusNotFound, Message: "Route not found."}
		} else if isForeignKeyViolation(err) {
			return &CustomError{Code: http.StatusBadRequest, Message: "One or more stops do not exist"}
		}
		return serverErr("edit route", err)
	}
	return nil
}

func (db *GormDB) DeleteRoute(rid string) error {
	res := db.DB.Delete(&model.Route{GormModel: model.GormModel{ID: rid}})
	if res.Error != nil {
		return serverErr("delete route", res.Error)
	}
	if res.RowsAffected == 0 {
		return &CustomError{Code: http.StatusNotFound, Message: "Route not found."}
	}
	return nil
}

// loadStops fills in the ordered stops (with Stop resolved) for the given routes.
func (db *GormDB) loadStops(routes []model.Route) error {
	if len(routes) == 0 {
		return nil
	}
	ids := make([]string, len(routes))
	byID := make(map[string]int, len(routes))
	for i, r := range routes {
		ids[i] = r.ID
		byID[r.ID] = i
	}

	var links []model.RouteStop
	if err := db.DB.Where("route_id IN ?", ids).Order("route_id ASC, position ASC").Find(&links).Error; err != nil {
		return err
	}
	if len(links) == 0 {
		return nil
	}

	stopIDs := make([]string, 0, len(links))
	seen := make(map[string]bool)
	for _, l := range links {
		if !seen[l.StopID] {
			seen[l.StopID] = true
			stopIDs = append(stopIDs, l.StopID)
		}
	}
	var stops []model.Stop
	if err := db.DB.Where("id IN ?", stopIDs).Find(&stops).Error; err != nil {
		return err
	}
	stopByID := make(map[string]model.Stop, len(stops))
	for _, s := range stops {
		stopByID[s.ID] = s
	}

	for i := range links {
		link := links[i]
		link.Stop = stopByID[link.StopID]
		ri := byID[link.RouteID]
		routes[ri].Stops = append(routes[ri].Stops, &link)
	}
	return nil
}

func (db *GormDB) FetchRoute(rid string, route *model.Route) error {
	if err := db.DB.Where("id = ?", rid).First(route).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &CustomError{Code: http.StatusNotFound, Message: "Route not found."}
		}
		return serverErr("fetch route", err)
	}
	routes := []model.Route{*route}
	if err := db.loadStops(routes); err != nil {
		return serverErr("fetch route stops", err)
	}
	*route = routes[0]
	return nil
}

func (db *GormDB) GetAllStops(stops *[]model.Stop) error {
	if err := db.DB.Order("name ASC").Find(stops).Error; err != nil {
		return serverErr("fetch stops", err)
	}
	return nil
}

func (db *GormDB) GetAllRoutes(routes *[]model.Route) error {
	if err := db.DB.Order("name ASC").Find(routes).Error; err != nil {
		return serverErr("fetch routes", err)
	}
	if err := db.loadStops(*routes); err != nil {
		return serverErr("fetch route stops", err)
	}
	return nil
}

func (db *GormDB) GetAllBuses(buses *[]model.Bus) error {
	if err := db.DB.Order("license ASC").Find(buses).Error; err != nil {
		return serverErr("fetch buses", err)
	}
	return nil
}

func (db *GormDB) GetAllRides(rides *[]model.Ride) error {
	if err := db.DB.Preload("Bus").Preload("Route").Preload("NextStop").Order("created_at ASC").Find(rides).Error; err != nil {
		return serverErr("fetch rides", err)
	}
	return nil
}

func (db *GormDB) GetRoutes(uid string, user *model.User) error {
	if err := db.DB.Preload("Routes.Stops.Stop").Where("id = ?", uid).First(user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &CustomError{Code: http.StatusNotFound, Message: "User not found."}
		}
		return serverErr("fetch routes", err)
	}
	for _, route := range user.Routes {
		sort.Slice(route.Stops, func(i, j int) bool { return route.Stops[i].Position < route.Stops[j].Position })
	}
	return nil
}

func (db *GormDB) GetStops(uid string, user *model.User) error {
	if err := db.DB.Preload("Stops").Where("id = ?", uid).First(user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &CustomError{Code: http.StatusNotFound, Message: "User not found."}
		}
		return serverErr("fetch stops", err)
	}
	return nil
}

func (db *GormDB) SaveRoute(uid, rid string) error {
	user := model.User{GormModel: model.GormModel{ID: uid}}
	route := model.Route{GormModel: model.GormModel{ID: rid}}
	if err := db.DB.Model(&user).Association("Routes").Append(&route); err != nil {
		if isForeignKeyViolation(err) {
			return &CustomError{Code: http.StatusNotFound, Message: "User or route not found."}
		}
		return serverErr("save route", err)
	}
	return nil
}

func (db *GormDB) SaveStop(uid, sid string) error {
	user := model.User{GormModel: model.GormModel{ID: uid}}
	stop := model.Stop{GormModel: model.GormModel{ID: sid}}
	if err := db.DB.Model(&user).Association("Stops").Append(&stop); err != nil {
		if isForeignKeyViolation(err) {
			return &CustomError{Code: http.StatusNotFound, Message: "User or stop not found."}
		}
		return serverErr("save stop", err)
	}
	return nil
}

func (db *GormDB) RemoveRoute(uid, rid string) error {
	user := model.User{GormModel: model.GormModel{ID: uid}}
	route := model.Route{GormModel: model.GormModel{ID: rid}}
	if err := db.DB.Model(&user).Association("Routes").Delete(&route); err != nil {
		return serverErr("remove route", err)
	}
	return nil
}

func (db *GormDB) RemoveStop(uid, sid string) error {
	user := model.User{GormModel: model.GormModel{ID: uid}}
	stop := model.Stop{GormModel: model.GormModel{ID: sid}}
	if err := db.DB.Model(&user).Association("Stops").Delete(&stop); err != nil {
		return serverErr("remove stop", err)
	}
	return nil
}

func (db *GormDB) AddRide(ride *model.Ride) error {
	// A new ride starts at the first stop of its route.
	if ride.NextStopID == "" {
		var link model.RouteStop
		if err := db.DB.Preload("Stop").Where("route_id = ?", ride.RouteID).Order("position ASC").First(&link).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return &CustomError{Code: http.StatusBadRequest, Message: "Route not found or has no stops."}
			}
			return serverErr("create ride", err)
		}
		ride.NextStopID = link.StopID
		ride.Latitude = link.Stop.Latitude
		ride.Longitude = link.Stop.Longitude
	}
	if err := db.DB.Create(ride).Error; err != nil {
		if isForeignKeyViolation(err) {
			return &CustomError{Code: http.StatusBadRequest, Message: "Bus, route or next stop does not exist."}
		}
		return serverErr("create ride", err)
	}
	return nil
}

func (db *GormDB) UpdateRide(rid string, cap int, long, lat float64, nextStopID string) error {
	updates := map[string]any{
		"latitude": lat, "longitude": long, "capacity": cap,
	}

	if nextStopID != "" {
		var ride model.Ride
		if err := db.DB.Where("id = ?", rid).First(&ride).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return &CustomError{Code: http.StatusNotFound, Message: "Ride not found."}
			}
			return serverErr("fetch ride", err)
		}
		var link model.RouteStop
		if err := db.DB.Where("route_id = ? AND stopid = ?", ride.RouteID, nextStopID).First(&link).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return &CustomError{Code: http.StatusBadRequest, Message: "Next stop is not on this ride's route."}
			}
			return serverErr("fetch route stop", err)
		}
		updates["stopid"] = nextStopID
	}

	res := db.DB.Model(&model.Ride{}).Where("id = ?", rid).Updates(updates)
	if res.Error != nil {
		return serverErr("update ride", res.Error)
	}
	if res.RowsAffected == 0 {
		return &CustomError{Code: http.StatusNotFound, Message: "Ride not found."}
	}
	return nil
}

func (db *GormDB) GetRide(rid string, ride *model.Ride) error {
	if err := db.DB.Preload("Bus").Preload("Route").Preload("NextStop").Where("id = ?", rid).First(ride).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &CustomError{Code: http.StatusNotFound, Message: "Ride not found."}
		}
		return serverErr("get ride", err)
	}
	return nil
}

func (db *GormDB) FindRideByRoute(rid string, rides *[]model.Ride) error {
	if err := db.DB.Preload("Bus").Preload("Route").Preload("NextStop").Where("routeid = ?", rid).Find(rides).Error; err != nil {
		return serverErr("find rides", err)
	}
	return nil
}

func (db *GormDB) FindRideByStops(start, stop string, rides *[]model.Ride) error {
	// Routes where `start` appears at an earlier position than `stop`.
	var routeIDs []string
	if err := db.DB.Table("route_stops AS s").
		Joins("JOIN route_stops AS t ON t.route_id = s.route_id AND t.position > s.position").
		Where("s.stopid = ? AND t.stopid = ?", start, stop).
		Distinct().
		Pluck("s.route_id", &routeIDs).Error; err != nil {
		return serverErr("find rides by stops", err)
	}
	if len(routeIDs) == 0 {
		*rides = []model.Ride{}
		return nil
	}
	if err := db.DB.Preload("Bus").Preload("Route").Preload("NextStop").
		Where("routeid IN ?", routeIDs).Find(rides).Error; err != nil {
		return serverErr("find rides by stops", err)
	}
	return nil
}

func (db *GormDB) FetchInbox(uid string, user *model.User) error {
	if err := db.DB.Preload("Inbox").Where("id = ?", uid).First(user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &CustomError{Code: http.StatusNotFound, Message: "User not found."}
		}
		return serverErr("fetch user inbox", err)
	}
	return nil
}

func (db *GormDB) SendMessages(users []string, msg string) error {
	if len(users) == 0 {
		return nil
	}
	msgs := make([]model.Messages, len(users))
	for i, uid := range users {
		msgs[i] = model.Messages{UserID: uid, Msg: msg}
	}
	if err := db.DB.Create(&msgs).Error; err != nil {
		return serverErr("send messages", err)
	}
	return nil
}

func (db *GormDB) DeleteMsg(uid, mid string) error {
	res := db.DB.Delete(&model.Messages{GormModel: model.GormModel{ID: mid}}, "userid = ?", uid)
	if res.Error != nil {
		return serverErr("delete message", res.Error)
	}
	if res.RowsAffected == 0 {
		return &CustomError{Code: http.StatusNotFound, Message: "Message not found."}
	}
	return nil
}

func (db *GormDB) VerifyRideNotify(rid string) error {
	var ride model.Ride
	if err := db.DB.Where("id = ?", rid).First(&ride).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &CustomError{Code: http.StatusNotFound, Message: "Ride not found."}
		}
		return serverErr("verify ride", err)
	}
	return nil
}

func (db *GormDB) AddRideNotification(sub *model.RideNotification) error {
	var existing model.RideNotification
	err := db.DB.Where("user_id = ? AND ride_id = ? AND stop_id = ?", sub.UserID, sub.RideID, sub.StopID).First(&existing).Error
	if err == nil {
		// Re-subscribing resets the alert so it can fire again.
		if err := db.DB.Model(&existing).Updates(map[string]any{
			"notify": sub.Notify, "notified": false,
		}).Error; err != nil {
			return serverErr("update ride notification", err)
		}
		*sub = existing
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return serverErr("fetch ride notification", err)
	}
	if err := db.DB.Create(sub).Error; err != nil {
		if isForeignKeyViolation(err) {
			return &CustomError{Code: http.StatusBadRequest, Message: "User, ride or stop does not exist."}
		}
		return serverErr("create ride notification", err)
	}
	return nil
}

func (db *GormDB) CancelRideNotification(uid, rid, sid string) error {
	res := db.DB.Where("user_id = ? AND ride_id = ? AND stop_id = ?", uid, rid, sid).
		Delete(&model.RideNotification{})
	if res.Error != nil {
		return serverErr("cancel ride notification", res.Error)
	}
	if res.RowsAffected == 0 {
		return &CustomError{Code: http.StatusNotFound, Message: "Notification not found."}
	}
	return nil
}

func (db *GormDB) GetRideNotifications(rid string, subs *[]model.RideNotification) error {
	if err := db.DB.Where("ride_id = ? AND notified = ?", rid, false).Find(subs).Error; err != nil {
		return serverErr("fetch ride notifications", err)
	}
	return nil
}

func (db *GormDB) MarkRideNotificationNotified(id string) error {
	if err := db.DB.Model(&model.RideNotification{}).Where("id = ?", id).Update("notified", true).Error; err != nil {
		return serverErr("mark ride notification notified", err)
	}
	return nil
}

func (db *GormDB) ViewStopUsers(sid string) ([]string, error) {
	var ids []string
	if err := db.DB.Table("user_stops").Where("stop_id = ?", sid).Pluck("user_id", &ids).Error; err != nil {
		return nil, serverErr("fetch stop users", err)
	}
	return ids, nil
}

func (db *GormDB) ViewRouteUsers(rid string) ([]string, error) {
	var ids []string
	if err := db.DB.Table("user_routes").Where("route_id = ?", rid).Pluck("user_id", &ids).Error; err != nil {
		return nil, serverErr("fetch route users", err)
	}
	return ids, nil
}

func (db *GormDB) DeleteUser(uid string) error {
	res := db.DB.Delete(&model.User{GormModel: model.GormModel{ID: uid}})
	if res.Error != nil {
		return serverErr("delete user", res.Error)
	}
	if res.RowsAffected == 0 {
		return &CustomError{Code: http.StatusNotFound, Message: "User not found."}
	}
	return nil
}

func (db *GormDB) CountAdmins() (int64, error) {
	var n int64
	if err := db.DB.Model(&model.User{}).Where("admin = ?", true).Count(&n).Error; err != nil {
		return 0, serverErr("count admins", err)
	}
	return n, nil
}

func (db *GormDB) UpdateUserPassword(uid, hashedPassword string) error {
	res := db.DB.Model(&model.User{}).Where("id = ?", uid).Update("password", hashedPassword)
	if res.Error != nil {
		return serverErr("update user password", res.Error)
	}
	if res.RowsAffected == 0 {
		return &CustomError{Code: http.StatusNotFound, Message: "User not found."}
	}
	return nil
}

// HashOTP hashes a reset code for storage/comparison. The JWT secret from
// the environment acts as a pepper when it is set.
func HashOTP(code string) string {
	sum := sha256.Sum256([]byte(os.Getenv("JWTSecret") + ":" + code))
	return hex.EncodeToString(sum[:])
}

func (db *GormDB) CreatePasswordResetOTP(otp *model.PasswordResetOTP) error {
	// A newly requested code supersedes any previous ones for this user.
	if err := db.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("userid = ?", otp.UserID).Delete(&model.PasswordResetOTP{}).Error; err != nil {
			return err
		}
		return tx.Create(otp).Error
	}); err != nil {
		return serverErr("create password reset otp", err)
	}
	return nil
}

func (db *GormDB) FetchLatestPasswordResetOTP(uid string, otp *model.PasswordResetOTP) error {
	if err := db.DB.Where("userid = ?", uid).Order("created_at DESC").First(otp).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &CustomError{Code: http.StatusNotFound, Message: "No reset code requested for this user."}
		}
		return serverErr("fetch password reset otp", err)
	}
	return nil
}

func (db *GormDB) FetchPasswordResetOTPByID(id string, otp *model.PasswordResetOTP) error {
	if err := db.DB.Where("id = ?", id).First(otp).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &CustomError{Code: http.StatusNotFound, Message: "Reset code not found."}
		}
		return serverErr("fetch password reset otp", err)
	}
	return nil
}

func (db *GormDB) UpdatePasswordResetOTP(id string, updates map[string]any) error {
	res := db.DB.Model(&model.PasswordResetOTP{}).Where("id = ?", id).Updates(updates)
	if res.Error != nil {
		return serverErr("update password reset otp", res.Error)
	}
	if res.RowsAffected == 0 {
		return &CustomError{Code: http.StatusNotFound, Message: "Reset code not found."}
	}
	return nil
}

func (db *GormDB) AddBus(bus *model.Bus) error {
	if err := db.DB.Create(bus).Error; err != nil {
		return serverErr("create bus", err)
	}
	return nil
}

func (db *GormDB) DeleteBus(bid string) error {
	res := db.DB.Delete(&model.Bus{GormModel: model.GormModel{ID: bid}})
	if res.Error != nil {
		return serverErr("delete bus", res.Error)
	}
	if res.RowsAffected == 0 {
		return &CustomError{Code: http.StatusNotFound, Message: "Bus not found."}
	}
	return nil
}
