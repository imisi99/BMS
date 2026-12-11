package handlers

import (
	"net/http"
	"sort"

	"BMS/model"
	"BMS/schemas"

	"github.com/gin-gonic/gin"
)

func viewStop(stop *model.Stop) schemas.ViewStop {
	return schemas.ViewStop{
		ID:        stop.ID,
		Name:      stop.Name,
		Latitude:  stop.Latitude,
		Longitude: stop.Longitude,
	}
}

func viewRoute(route *model.Route) schemas.ViewRoute {
	stops := make([]schemas.ViewRouteStop, 0, len(route.Stops))
	sorted := make([]*model.RouteStop, len(route.Stops))
	copy(sorted, route.Stops)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Position < sorted[j].Position })
	for _, link := range sorted {
		stops = append(stops, schemas.ViewRouteStop{
			StopID:    link.StopID,
			Name:      link.Stop.Name,
			Position:  link.Position,
			Latitude:  link.Stop.Latitude,
			Longitude: link.Stop.Longitude,
		})
	}
	return schemas.ViewRoute{
		RouteID: route.ID,
		Name:    route.Name,
		Stops:   stops,
	}
}

func (s *Service) CreateStop(ctx *gin.Context) {
	if _, ok := s.requireAuth(ctx, true); !ok {
		return
	}

	var payload schemas.CreateStop
	if err := ctx.BindJSON(&payload); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{"msg": "Failed to parse payload"})
		return
	}

	stop := model.Stop{
		Name:      payload.Name,
		Longitude: payload.Longitude,
		Latitude:  payload.Latitude,
	}

	if err := s.DB.AddStop(&stop); err != nil {
		respondError(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"msg": "Stop Created successfully.", "stop": stop})
}

func (s *Service) EditStop(ctx *gin.Context) {
	if _, ok := s.requireAuth(ctx, true); !ok {
		return
	}

	var payload schemas.EditStop
	if err := ctx.BindJSON(&payload); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{"msg": "Failed to parse payload"})
		return
	}

	if err := s.DB.EditStop(payload.StopID, payload.Name, payload.Longitude, payload.Latitude); err != nil {
		respondError(ctx, err)
		return
	}

	// Alert users who saved this stop.
	if s.Notification != nil {
		if users, err := s.DB.ViewStopUsers(payload.StopID); err == nil {
			s.Notification.NotifyStopChange(users, payload.StopID)
		}
	}

	ctx.JSON(http.StatusAccepted, gin.H{"msg": "Stop Updated successfully."})
}

func (s *Service) DeleteStop(ctx *gin.Context) {
	if _, ok := s.requireAuth(ctx, true); !ok {
		return
	}

	var payload schemas.UpdateStop
	if err := ctx.BindJSON(&payload); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{"msg": "Failed to parse payload"})
		return
	}

	if err := s.DB.DeleteStop(payload.StopID); err != nil {
		respondError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"msg": "Stop Deleted successfully."})
}

func (s *Service) CreateRoute(ctx *gin.Context) {
	if _, ok := s.requireAuth(ctx, true); !ok {
		return
	}

	var payload schemas.CreateRoute
	if err := ctx.BindJSON(&payload); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{"msg": "Failed to parse payload"})
		return
	}

	if len(payload.Stops) == 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"msg": "A route must contain at least one stop."})
		return
	}

	route := model.Route{
		Name: payload.Name,
	}

	if err := s.DB.AddRoute(&route, payload.Stops); err != nil {
		respondError(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"msg": "Route Created successfully.", "id": route.ID})
}

func (s *Service) EditRoute(ctx *gin.Context) {
	if _, ok := s.requireAuth(ctx, true); !ok {
		return
	}

	var payload schemas.EditRoute
	if err := ctx.BindJSON(&payload); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{"msg": "Failed to parse payload"})
		return
	}

	if len(payload.Stops) == 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"msg": "A route must contain at least one stop."})
		return
	}

	if err := s.DB.EditRoute(payload.RouteID, payload.Name, payload.Stops); err != nil {
		respondError(ctx, err)
		return
	}

	// Alert users who saved this route.
	if s.Notification != nil {
		if users, err := s.DB.ViewRouteUsers(payload.RouteID); err == nil {
			s.Notification.NotifyRouteChange(users, payload.RouteID)
		}
	}

	ctx.JSON(http.StatusAccepted, gin.H{"msg": "Route Updated successfully."})
}

func (s *Service) DeleteRoute(ctx *gin.Context) {
	if _, ok := s.requireAuth(ctx, true); !ok {
		return
	}

	var payload schemas.UpdateRoute
	if err := ctx.BindJSON(&payload); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{"msg": "Failed to parse payload"})
		return
	}

	if err := s.DB.DeleteRoute(payload.RouteID); err != nil {
		respondError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"msg": "Route Deleted successfully."})
}

// ListStops returns every stop in the catalogue.
func (s *Service) ListStops(ctx *gin.Context) {
	if _, ok := s.requireAuth(ctx, false); !ok {
		return
	}

	var stops []model.Stop
	if err := s.DB.GetAllStops(&stops); err != nil {
		respondError(ctx, err)
		return
	}

	response := make([]schemas.ViewStop, 0, len(stops))
	for i := range stops {
		response = append(response, viewStop(&stops[i]))
	}

	ctx.JSON(http.StatusOK, gin.H{"stops": response})
}

// ListRoutes returns every route (with ordered stops) in the catalogue.
func (s *Service) ListRoutes(ctx *gin.Context) {
	if _, ok := s.requireAuth(ctx, false); !ok {
		return
	}

	var routes []model.Route
	if err := s.DB.GetAllRoutes(&routes); err != nil {
		respondError(ctx, err)
		return
	}

	response := make([]schemas.ViewRoute, 0, len(routes))
	for i := range routes {
		response = append(response, viewRoute(&routes[i]))
	}

	ctx.JSON(http.StatusOK, gin.H{"routes": response})
}

// GetRouteDetails returns one route with its ordered stops: ?route_id=...
func (s *Service) GetRouteDetails(ctx *gin.Context) {
	if _, ok := s.requireAuth(ctx, false); !ok {
		return
	}

	routeID := ctx.Query("route_id")
	if routeID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"msg": "route_id query parameter is required."})
		return
	}

	var route model.Route
	if err := s.DB.FetchRoute(routeID, &route); err != nil {
		respondError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"route": viewRoute(&route)})
}
