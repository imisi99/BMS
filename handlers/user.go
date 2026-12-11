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
