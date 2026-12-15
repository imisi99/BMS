package handlers

import (
	"net/http"

	"BMS/model"
	"BMS/schemas"

	"github.com/gin-gonic/gin"
)

// availableSeats is the free seats on a ride: total bus capacity minus the
// ride's current occupancy.
func availableSeats(ride *model.Ride) int {
	if ride.Bus == nil {
		return 0
	}
	free := ride.Bus.Capacity - ride.Capacity
	if free < 0 {
		return 0
	}
	return free
}

func viewRide(ride *model.Ride) schemas.ViewRide {
	view := schemas.ViewRide{
		RideID:    ride.ID,
		RouteID:   ride.RouteID,
		Available: availableSeats(ride),
		Latitude:  ride.Latitude,
		Longitude: ride.Longitude,
	}
	if ride.Bus != nil {
		view.BusCapacity = ride.Bus.Capacity
	}
	if ride.Route != nil {
		view.RouteName = ride.Route.Name
	}
	if ride.NextStop != nil {
		view.NextStopID = ride.NextStop.ID
		view.NextStop = ride.NextStop.Name
	}
	return view
}

func findRideResponse(ride *model.Ride) schemas.FindRidesRespsonse {
	v := viewRide(ride)
	return schemas.FindRidesRespsonse{
		RideID:      v.RideID,
		RouteID:     v.RouteID,
		RouteName:   v.RouteName,
		NextStopID:  v.NextStopID,
		NextStop:    v.NextStop,
		Available:   v.Available,
		BusCapacity: v.BusCapacity,
		Latitude:    v.Latitude,
		Longitude:   v.Longitude,
	}
}

// Create a ride for a bus on a route (admin only; starts at the route's first stop)
// @Description Create a ride for a bus on a route (admin only; starts at the route's first stop)
// @Tags Admin · Rides
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param payload body schemas.CreateRide true "Request payload"
// @Success 201 {object} map[string]interface{} "Success"
// @Failure 400 {object} map[string]interface{} "Error"
// @Failure 401 {object} map[string]interface{} "Error"
// @Failure 403 {object} map[string]interface{} "Error"
// @Failure 500 {object} map[string]interface{} "Error"
// @Router /api/admin/create-ride [post]
func (s *Service) CreateRide(ctx *gin.Context) {
	if _, ok := s.requireAuth(ctx, true); !ok {
		return
	}

	var payload schemas.CreateRide
	if err := ctx.BindJSON(&payload); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{"msg": "Failed to parse payload."})
		return
	}

	// Next stop, occupancy and coordinates are derived from the route's
	// first stop by the DB layer.
	ride := model.Ride{
		RouteID: payload.RouteID,
		BusID:   payload.BusID,
	}

	if err := s.DB.AddRide(&ride); err != nil {
		respondError(ctx, err)
		return
	}

	s.invalidateCache()
	ctx.JSON(http.StatusCreated, gin.H{"msg": "Ride created successfully.", "id": ride.ID})
}

// Update ride telemetry: occupancy, GPS position and optionally next stop (admin only; triggers arrival alerts)
// @Description Update ride telemetry: occupancy, GPS position and optionally next stop (admin only; triggers arrival alerts)
// @Tags Admin · Rides
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param payload body schemas.UpdateRide true "Request payload"
// @Success 202 {object} map[string]interface{} "Success"
// @Failure 400 {object} map[string]interface{} "Error"
// @Failure 401 {object} map[string]interface{} "Error"
// @Failure 403 {object} map[string]interface{} "Error"
// @Failure 404 {object} map[string]interface{} "Error"
// @Failure 500 {object} map[string]interface{} "Error"
// @Router /api/admin/update-ride [put]
func (s *Service) UpdateRide(ctx *gin.Context) {
	if _, ok := s.requireAuth(ctx, true); !ok {
		return
	}

	var payload schemas.UpdateRide
	if err := ctx.BindJSON(&payload); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{"msg": "Failed to parse payload."})
		return
	}

	if err := s.DB.UpdateRide(payload.RideID, payload.Capacity, payload.Longitude, payload.Latitude, payload.NextStopID); err != nil {
		respondError(ctx, err)
		return
	}

	s.invalidateCache()

	if s.Notification != nil {
		s.Notification.CheckRide(payload.RideID)
	}

	ctx.JSON(http.StatusAccepted, gin.H{"msg": "Ride updated successfully."})
}

// Get one ride's live state: route, next stop, available seats and GPS position
// @Description Get one ride's live state: route, next stop, available seats and GPS position
// @Tags Rides
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param ride_id query string true "Ride ID"
// @Success 200 {object} map[string]interface{} "Success"
// @Failure 400 {object} map[string]interface{} "Error"
// @Failure 401 {object} map[string]interface{} "Error"
// @Failure 404 {object} map[string]interface{} "Error"
// @Failure 500 {object} map[string]interface{} "Error"
// @Router /api/user/ride [get]
func (s *Service) GetRide(ctx *gin.Context) {
	if _, ok := s.requireAuth(ctx, false); !ok {
		return
	}

	rideID := ctx.Query("ride_id")
	if rideID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"msg": "ride_id query parameter is required."})
		return
	}

	key := "ride:" + rideID
	var cached schemas.ViewRide
	if s.cachedJSON(key, &cached) {
		ctx.JSON(http.StatusOK, gin.H{"ride": cached})
		return
	}

	var ride model.Ride
	if err := s.DB.GetRide(rideID, &ride); err != nil {
		respondError(ctx, err)
		return
	}

	view := viewRide(&ride)
	s.cacheJSON(key, view, rideTTL)

	ctx.JSON(http.StatusOK, gin.H{"ride": view})
}

// Find rides running on a route
// @Description Find rides running on a route
// @Tags Rides
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param route_id query string true "Route ID"
// @Success 200 {object} map[string]interface{} "Success"
// @Failure 400 {object} map[string]interface{} "Error"
// @Failure 401 {object} map[string]interface{} "Error"
// @Failure 500 {object} map[string]interface{} "Error"
// @Router /api/user/find-ride-route [get]
func (s *Service) FindRideByRoute(ctx *gin.Context) {
	if _, ok := s.requireAuth(ctx, false); !ok {
		return
	}

	routeID := ctx.Query("route_id")
	if routeID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"msg": "route_id query parameter is required."})
		return
	}

	key := "find:route:" + routeID
	var response []schemas.FindRidesRespsonse
	if s.cachedJSON(key, &response) {
		ctx.JSON(http.StatusOK, gin.H{"rides": response})
		return
	}

	var rides []model.Ride
	if err := s.DB.FindRideByRoute(routeID, &rides); err != nil {
		respondError(ctx, err)
		return
	}

	response = make([]schemas.FindRidesRespsonse, 0, len(rides))
	for i := range rides {
		response = append(response, findRideResponse(&rides[i]))
	}
	s.cacheJSON(key, response, rideListTTL)

	ctx.JSON(http.StatusOK, gin.H{"rides": response})
}

// Find rides whose route passes start_id before stop_id
// @Description Find rides whose route passes start_id before stop_id
// @Tags Rides
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param start_id query string true "Start (origin) stop ID"
// @Param stop_id query string true "Destination stop ID"
// @Success 200 {object} map[string]interface{} "Success"
// @Failure 400 {object} map[string]interface{} "Error"
// @Failure 401 {object} map[string]interface{} "Error"
// @Failure 500 {object} map[string]interface{} "Error"
// @Router /api/user/find-ride-stop [get]
func (s *Service) FindRideByStops(ctx *gin.Context) {
	if _, ok := s.requireAuth(ctx, false); !ok {
		return
	}

	start := ctx.Query("start_id")
	stop := ctx.Query("stop_id")
	if start == "" || stop == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"msg": "start_id and stop_id query parameters are required."})
		return
	}

	key := "find:stops:" + start + ":" + stop
	var response []schemas.FindRidesRespsonse
	if s.cachedJSON(key, &response) {
		ctx.JSON(http.StatusOK, gin.H{"rides": response})
		return
	}

	var rides []model.Ride
	if err := s.DB.FindRideByStops(start, stop, &rides); err != nil {
		respondError(ctx, err)
		return
	}

	response = make([]schemas.FindRidesRespsonse, 0, len(rides))
	for i := range rides {
		response = append(response, findRideResponse(&rides[i]))
	}
	s.cacheJSON(key, response, rideListTTL)

	ctx.JSON(http.StatusOK, gin.H{"rides": response})
}

// ListRides returns every ride in the catalogue (discovery endpoint).
// List every ride in the catalogue
// @Description List every ride in the catalogue
// @Tags Catalogue
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "Success"
// @Failure 400 {object} map[string]interface{} "Error"
// @Failure 401 {object} map[string]interface{} "Error"
// @Failure 500 {object} map[string]interface{} "Error"
// @Router /api/user/catalog/rides [get]
func (s *Service) ListRides(ctx *gin.Context) {
	if _, ok := s.requireAuth(ctx, false); !ok {
		return
	}

	var response []schemas.FindRidesRespsonse
	if s.cachedJSON("catalog:rides", &response) {
		ctx.JSON(http.StatusOK, gin.H{"rides": response})
		return
	}

	var rides []model.Ride
	if err := s.DB.GetAllRides(&rides); err != nil {
		respondError(ctx, err)
		return
	}

	response = make([]schemas.FindRidesRespsonse, 0, len(rides))
	for i := range rides {
		response = append(response, findRideResponse(&rides[i]))
	}
	s.cacheJSON("catalog:rides", response, rideListTTL)

	ctx.JSON(http.StatusOK, gin.H{"rides": response})
}
