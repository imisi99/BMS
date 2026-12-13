// Package handlers
package handlers

import (
	"log"
	"net/http"
	"sort"
	"time"

	"BMS/model"
	"BMS/schemas"

	"github.com/gin-gonic/gin"
)

// Register a new passenger account (returns a JWT)
// @Description Register a new passenger account (returns a JWT)
// @Tags Auth
// @Accept json
// @Produce json
// @Param payload body schemas.AddUser true "Request payload"
// @Success 200 {object} map[string]interface{} "Success"
// @Failure 400 {object} map[string]interface{} "Error"
// @Failure 422 {object} map[string]interface{} "Error"
// @Failure 500 {object} map[string]interface{} "Error"
// @Router /signup [post]
func (s *Service) AddUser(ctx *gin.Context) {
	var payload schemas.AddUser

	if err := ctx.BindJSON(&payload); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{"msg": "Failed to parse the payload."})
		return
	}

	hashedPass, err := s.HashPassword(payload.Password)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"msg": "Failed to hash password."})
		return
	}

	user := model.User{
		FullName: payload.FullName,
		UserName: payload.UserName,
		Email:    payload.Email,
		Password: hashedPass,
	}

	if err := s.DB.AddUser(&user); err != nil {
		respondError(ctx, err)
		return
	}

	token, err := s.GenerateJWT(user.ID, "login", false, JWTExpiry)
	if err != nil {
		log.Println("Failed to generate token -> ", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"msg": "Failed to create access token."})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"msg": "User created successfully.", "token": token})
}

// Log in with username/email and password (returns a JWT)
// @Description Log in with username/email and password (returns a JWT)
// @Tags Auth
// @Accept json
// @Produce json
// @Param payload body schemas.VerifyUser true "Request payload"
// @Success 200 {object} map[string]interface{} "Success"
// @Failure 400 {object} map[string]interface{} "Error"
// @Failure 404 {object} map[string]interface{} "Error"
// @Failure 422 {object} map[string]interface{} "Error"
// @Failure 500 {object} map[string]interface{} "Error"
// @Router /login [post]
func (s *Service) VerifyUser(ctx *gin.Context) {
	var payload schemas.VerifyUser

	if err := ctx.BindJSON(&payload); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{"msg": "Failed to parse the payload."})
		return
	}

	var token string

	token, err := s.Authorization(payload)
	if err != nil {
		respondError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"token": token})
}

// Save a route to the user's favourites
// @Description Save a route to the user's favourites
// @Tags Saved
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param payload body schemas.UpdateRoute true "Request payload"
// @Success 200 {object} map[string]interface{} "Success"
// @Failure 400 {object} map[string]interface{} "Error"
// @Failure 401 {object} map[string]interface{} "Error"
// @Failure 500 {object} map[string]interface{} "Error"
// @Router /api/user/save-route [put]
func (s *Service) SaveRoute(ctx *gin.Context) {
	uid := ctx.GetString("userID")
	purpose := ctx.GetString("purpose")
	if err := s.VerifyAuth(uid, purpose); err != nil {
		respondError(ctx, err)
		return
	}

	var payload schemas.UpdateRoute
	if err := ctx.BindJSON(&payload); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{"msg": "Failed to parse the payload."})
		return
	}

	if err := s.DB.SaveRoute(uid, payload.RouteID); err != nil {
		respondError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"msg": "Route saved successfully."})
}

// Save a stop to the user's favourites
// @Description Save a stop to the user's favourites
// @Tags Saved
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param payload body schemas.UpdateStop true "Request payload"
// @Success 200 {object} map[string]interface{} "Success"
// @Failure 400 {object} map[string]interface{} "Error"
// @Failure 401 {object} map[string]interface{} "Error"
// @Failure 500 {object} map[string]interface{} "Error"
// @Router /api/user/save-stop [put]
func (s *Service) SaveStop(ctx *gin.Context) {
	uid := ctx.GetString("userID")
	purpose := ctx.GetString("purpose")
	if err := s.VerifyAuth(uid, purpose); err != nil {
		respondError(ctx, err)
		return
	}

	var payload schemas.UpdateStop
	if err := ctx.BindJSON(&payload); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{"msg": "Failed to parse the payload."})
		return
	}

	if err := s.DB.SaveStop(uid, payload.StopID); err != nil {
		respondError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"msg": "Stop saved successfully."})
}

// List the user's saved routes (with first/last stop names)
// @Description List the user's saved routes (with first/last stop names)
// @Tags Saved
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "Success"
// @Failure 400 {object} map[string]interface{} "Error"
// @Failure 401 {object} map[string]interface{} "Error"
// @Failure 500 {object} map[string]interface{} "Error"
// @Router /api/user/routes [get]
func (s *Service) GetRoutes(ctx *gin.Context) {
	uid := ctx.GetString("userID")
	purpose := ctx.GetString("purpose")
	if err := s.VerifyAuth(uid, purpose); err != nil {
		respondError(ctx, err)
		return
	}

	var user model.User
	if err := s.DB.GetRoutes(uid, &user); err != nil {
		respondError(ctx, err)
		return
	}

	var routes []schemas.ViewSavedRoutes
	for _, route := range user.Routes {
		sort.Slice(route.Stops, func(i, j int) bool { return route.Stops[i].Position < route.Stops[j].Position })
		view := schemas.ViewSavedRoutes{
			RouteID: route.ID,
			Name:    route.Name,
		}
		if len(route.Stops) > 0 {
			view.Start = route.Stops[0].Stop.Name
			view.Stop = route.Stops[len(route.Stops)-1].Stop.Name
		}
		routes = append(routes, view)
	}

	ctx.JSON(http.StatusOK, gin.H{"routes": routes})
}

// List the user's saved stops
// @Description List the user's saved stops
// @Tags Saved
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "Success"
// @Failure 400 {object} map[string]interface{} "Error"
// @Failure 401 {object} map[string]interface{} "Error"
// @Failure 500 {object} map[string]interface{} "Error"
// @Router /api/user/stops [get]
func (s *Service) GetStops(ctx *gin.Context) {
	uid := ctx.GetString("userID")
	purpose := ctx.GetString("purpose")
	if err := s.VerifyAuth(uid, purpose); err != nil {
		respondError(ctx, err)
		return
	}

	var user model.User
	if err := s.DB.GetStops(uid, &user); err != nil {
		respondError(ctx, err)
		return
	}

	var stops []schemas.ViewSavedStops
	for _, stop := range user.Stops {
		stops = append(stops, schemas.ViewSavedStops{
			StopID: stop.ID,
			Name:   stop.Name,
		})
	}

	ctx.JSON(http.StatusOK, gin.H{"stops": stops})
}

// Remove a route from the user's favourites
// @Description Remove a route from the user's favourites
// @Tags Saved
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param payload body schemas.UpdateRoute true "Request payload"
// @Success 200 {object} map[string]interface{} "Success"
// @Failure 400 {object} map[string]interface{} "Error"
// @Failure 401 {object} map[string]interface{} "Error"
// @Failure 500 {object} map[string]interface{} "Error"
// @Router /api/user/rem-route [delete]
func (s *Service) RemoveRoute(ctx *gin.Context) {
	uid := ctx.GetString("userID")
	purpose := ctx.GetString("purpose")
	if err := s.VerifyAuth(uid, purpose); err != nil {
		respondError(ctx, err)
		return
	}

	var payload schemas.UpdateRoute
	if err := ctx.BindJSON(&payload); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{"msg": "Failed to parse the payload."})
		return
	}

	if err := s.DB.RemoveRoute(uid, payload.RouteID); err != nil {
		respondError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"msg": "Route removed successfully."})
}

// Remove a stop from the user's favourites
// @Description Remove a stop from the user's favourites
// @Tags Saved
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param payload body schemas.UpdateStop true "Request payload"
// @Success 200 {object} map[string]interface{} "Success"
// @Failure 400 {object} map[string]interface{} "Error"
// @Failure 401 {object} map[string]interface{} "Error"
// @Failure 500 {object} map[string]interface{} "Error"
// @Router /api/user/rem-stop [delete]
func (s *Service) RemoveStop(ctx *gin.Context) {
	uid := ctx.GetString("userID")
	purpose := ctx.GetString("purpose")
	if err := s.VerifyAuth(uid, purpose); err != nil {
		respondError(ctx, err)
		return
	}

	var payload schemas.UpdateStop
	if err := ctx.BindJSON(&payload); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{"msg": "Failed to parse the payload."})
		return
	}

	if err := s.DB.RemoveStop(uid, payload.StopID); err != nil {
		respondError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"msg": "Stop removed successfully."})
}

// Subscribe to an arrival alert: notify this user when the ride is within `notify` stops of the given stop
// @Description Subscribe to an arrival alert: notify this user when the ride is within `notify` stops of the given stop
// @Tags Notifications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param payload body schemas.SetNotificationRide true "Request payload"
// @Success 200 {object} map[string]interface{} "Success"
// @Failure 400 {object} map[string]interface{} "Error"
// @Failure 401 {object} map[string]interface{} "Error"
// @Failure 500 {object} map[string]interface{} "Error"
// @Router /api/user/notify [post]
func (s *Service) SetRideNotification(ctx *gin.Context) {
	uid, ok := s.requireAuth(ctx, false)
	if !ok {
		return
	}

	var payload schemas.SetNotificationRide
	if err := ctx.BindJSON(&payload); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{"msg": "Failed to parse payload."})
		return
	}

	if payload.Notify < 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"msg": "notify must be >= 0."})
		return
	}

	var err error
	if s.Notification != nil {
		err = s.Notification.NotifyRide(payload.RideID, payload.StopID, uid, payload.Notify)
	} else {
		err = s.DB.AddRideNotification(&model.RideNotification{
			UserID: uid,
			RideID: payload.RideID,
			StopID: payload.StopID,
			Notify: payload.Notify,
		})
	}
	if err != nil {
		respondError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"msg": "Notification set successfully."})
}

// Cancel an arrival-alert subscription
// @Description Cancel an arrival-alert subscription
// @Tags Notifications
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param payload body schemas.CancelRideNotify true "Request payload"
// @Success 200 {object} map[string]interface{} "Success"
// @Failure 400 {object} map[string]interface{} "Error"
// @Failure 401 {object} map[string]interface{} "Error"
// @Failure 500 {object} map[string]interface{} "Error"
// @Router /api/user/notify [delete]
func (s *Service) CancelRideNotification(ctx *gin.Context) {
	uid, ok := s.requireAuth(ctx, false)
	if !ok {
		return
	}

	var payload schemas.CancelRideNotify
	if err := ctx.BindJSON(&payload); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{"msg": "Failed to parse payload."})
		return
	}

	if err := s.DB.CancelRideNotification(uid, payload.RideID, payload.StopID); err != nil {
		respondError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"msg": "Notification cancelled successfully."})
}

// Fetch the user's inbox messages (arrival alerts, route/stop change notices)
// @Description Fetch the user's inbox messages (arrival alerts, route/stop change notices)
// @Tags Inbox
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "Success"
// @Failure 400 {object} map[string]interface{} "Error"
// @Failure 401 {object} map[string]interface{} "Error"
// @Failure 500 {object} map[string]interface{} "Error"
// @Router /api/user/inbox [get]
func (s *Service) FetchInbox(ctx *gin.Context) {
	uid := ctx.GetString("userID")
	purpose := ctx.GetString("purpose")
	if err := s.VerifyAuth(uid, purpose); err != nil {
		respondError(ctx, err)
		return
	}

	var user model.User
	if err := s.DB.FetchInbox(uid, &user); err != nil {
		respondError(ctx, err)
		return
	}

	var inbox []schemas.ViewInbox
	for _, msg := range user.Inbox {
		inbox = append(inbox, schemas.ViewInbox{
			MsgID: msg.ID,
			Msg:   msg.Msg,
			Rec:   msg.CreatedAt.Format(time.RFC3339),
		})
	}

	ctx.JSON(http.StatusOK, gin.H{"inbox": inbox})
}

// Delete an inbox message
// @Description Delete an inbox message
// @Tags Inbox
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param payload body schemas.DeleteMsg true "Request payload"
// @Success 200 {object} map[string]interface{} "Success"
// @Failure 400 {object} map[string]interface{} "Error"
// @Failure 401 {object} map[string]interface{} "Error"
// @Failure 500 {object} map[string]interface{} "Error"
// @Router /api/user/del-msg [delete]
func (s *Service) DeleteMsg(ctx *gin.Context) {
	uid := ctx.GetString("userID")
	purpose := ctx.GetString("purpose")
	if err := s.VerifyAuth(uid, purpose); err != nil {
		respondError(ctx, err)
		return
	}

	var payload schemas.DeleteMsg
	if err := ctx.BindJSON(&payload); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{"msg": "Failed to parse payload."})
		return
	}

	if err := s.DB.DeleteMsg(uid, payload.MsgID); err != nil {
		respondError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"msg": "Message deleted successfully."})
}
