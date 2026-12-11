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

	ctx.JSON(http.StatusCreated, gin.H{"msg": "Ride created successfully.", "id": ride.ID})
}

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

	if s.Notification != nil {
		s.Notification.CheckRide(payload.RideID)
	}

	ctx.JSON(http.StatusAccepted, gin.H{"msg": "Ride updated successfully."})
}

func (s *Service) GetRide(ctx *gin.Context) {
	if _, ok := s.requireAuth(ctx, false); !ok {
		return
	}

	rideID := ctx.Query("ride_id")
	if rideID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"msg": "ride_id query parameter is required."})
		return
	}

	var ride model.Ride
	if err := s.DB.GetRide(rideID, &ride); err != nil {
		respondError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"ride": viewRide(&ride)})
}

func (s *Service) FindRideByRoute(ctx *gin.Context) {
	if _, ok := s.requireAuth(ctx, false); !ok {
		return
	}

	routeID := ctx.Query("route_id")
	if routeID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"msg": "route_id query parameter is required."})
		return
	}

	var rides []model.Ride
	if err := s.DB.FindRideByRoute(routeID, &rides); err != nil {
		respondError(ctx, err)
		return
	}

	response := make([]schemas.FindRidesRespsonse, 0, len(rides))
	for i := range rides {
		response = append(response, findRideResponse(&rides[i]))
	}

	ctx.JSON(http.StatusOK, gin.H{"rides": response})
}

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

	var rides []model.Ride
	if err := s.DB.FindRideByStops(start, stop, &rides); err != nil {
		respondError(ctx, err)
		return
	}

	response := make([]schemas.FindRidesRespsonse, 0, len(rides))
	for i := range rides {
		response = append(response, findRideResponse(&rides[i]))
	}

	ctx.JSON(http.StatusOK, gin.H{"rides": response})
}

// ListRides returns every ride in the catalogue (discovery endpoint).
func (s *Service) ListRides(ctx *gin.Context) {
	if _, ok := s.requireAuth(ctx, false); !ok {
		return
	}

	var rides []model.Ride
	if err := s.DB.GetAllRides(&rides); err != nil {
		respondError(ctx, err)
		return
	}

	response := make([]schemas.FindRidesRespsonse, 0, len(rides))
	for i := range rides {
		response = append(response, findRideResponse(&rides[i]))
	}

	ctx.JSON(http.StatusOK, gin.H{"rides": response})
}
