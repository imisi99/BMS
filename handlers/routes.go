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

// Create a stop (admin only)
// @Description Create a stop (admin only)
// @Tags Admin · Stops & Routes
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param payload body schemas.CreateStop true "Request payload"
// @Success 201 {object} map[string]interface{} "Success"
// @Failure 400 {object} map[string]interface{} "Error"
// @Failure 401 {object} map[string]interface{} "Error"
// @Failure 403 {object} map[string]interface{} "Error"
// @Failure 422 {object} map[string]interface{} "Error"
// @Failure 500 {object} map[string]interface{} "Error"
// @Router /api/admin/create-stop [post]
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

	s.invalidateCache()
	ctx.JSON(http.StatusCreated, gin.H{"msg": "Stop Created successfully.", "stop": stop})
}

// Update a stop; users who saved it get an inbox message (admin only)
// @Description Update a stop; users who saved it get an inbox message (admin only)
// @Tags Admin · Stops & Routes
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param payload body schemas.EditStop true "Request payload"
// @Success 202 {object} map[string]interface{} "Success"
// @Failure 400 {object} map[string]interface{} "Error"
// @Failure 401 {object} map[string]interface{} "Error"
// @Failure 403 {object} map[string]interface{} "Error"
// @Failure 404 {object} map[string]interface{} "Error"
// @Failure 422 {object} map[string]interface{} "Error"
// @Failure 500 {object} map[string]interface{} "Error"
// @Router /api/admin/update-stop [put]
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

	s.invalidateCache()

	// Alert users who saved this stop.
	if s.Notification != nil {
		if users, err := s.DB.ViewStopUsers(payload.StopID); err == nil {
			s.Notification.NotifyStopChange(users, payload.StopID)
		}
	}

	ctx.JSON(http.StatusAccepted, gin.H{"msg": "Stop Updated successfully."})
}

// Delete a stop (admin only)
// @Description Delete a stop (admin only)
// @Tags Admin · Stops & Routes
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param payload body schemas.UpdateStop true "Request payload"
// @Success 200 {object} map[string]interface{} "Success"
// @Failure 400 {object} map[string]interface{} "Error"
// @Failure 401 {object} map[string]interface{} "Error"
// @Failure 500 {object} map[string]interface{} "Error"
// @Router /api/admin/del-stop [delete]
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

	s.invalidateCache()
	ctx.JSON(http.StatusOK, gin.H{"msg": "Stop Deleted successfully."})
}

// Create a route from an ordered list of stop IDs (admin only)
// @Description Create a route from an ordered list of stop IDs (admin only)
// @Tags Admin · Stops & Routes
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param payload body schemas.CreateRoute true "Request payload"
// @Success 201 {object} map[string]interface{} "Success"
// @Failure 400 {object} map[string]interface{} "Error"
// @Failure 401 {object} map[string]interface{} "Error"
// @Failure 403 {object} map[string]interface{} "Error"
// @Failure 422 {object} map[string]interface{} "Error"
// @Failure 500 {object} map[string]interface{} "Error"
// @Router /api/admin/create-route [post]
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

	s.invalidateCache()
	ctx.JSON(http.StatusCreated, gin.H{"msg": "Route Created successfully.", "id": route.ID})
}

// Rename a route and/or replace its ordered stops; users who saved it get an inbox message (admin only)
// @Description Rename a route and/or replace its ordered stops; users who saved it get an inbox message (admin only)
// @Tags Admin · Stops & Routes
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param payload body schemas.EditRoute true "Request payload"
// @Success 202 {object} map[string]interface{} "Success"
// @Failure 400 {object} map[string]interface{} "Error"
// @Failure 401 {object} map[string]interface{} "Error"
// @Failure 403 {object} map[string]interface{} "Error"
// @Failure 404 {object} map[string]interface{} "Error"
// @Failure 422 {object} map[string]interface{} "Error"
// @Failure 500 {object} map[string]interface{} "Error"
// @Router /api/admin/update-route [put]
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

	s.invalidateCache()

	// Alert users who saved this route.
	if s.Notification != nil {
		if users, err := s.DB.ViewRouteUsers(payload.RouteID); err == nil {
			s.Notification.NotifyRouteChange(users, payload.RouteID)
		}
	}

	ctx.JSON(http.StatusAccepted, gin.H{"msg": "Route Updated successfully."})
}

// Delete a route (admin only)
// @Description Delete a route (admin only)
// @Tags Admin · Stops & Routes
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param payload body schemas.UpdateRoute true "Request payload"
// @Success 200 {object} map[string]interface{} "Success"
// @Failure 400 {object} map[string]interface{} "Error"
// @Failure 401 {object} map[string]interface{} "Error"
// @Failure 500 {object} map[string]interface{} "Error"
// @Router /api/admin/del-route [delete]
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

	s.invalidateCache()
	ctx.JSON(http.StatusOK, gin.H{"msg": "Route Deleted successfully."})
}

// ListStops returns every stop in the catalogue.
// List every stop in the catalogue
// @Description List every stop in the catalogue
// @Tags Catalogue
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "Success"
// @Failure 400 {object} map[string]interface{} "Error"
// @Failure 401 {object} map[string]interface{} "Error"
// @Failure 500 {object} map[string]interface{} "Error"
// @Router /api/user/catalog/stops [get]
func (s *Service) ListStops(ctx *gin.Context) {
	if _, ok := s.requireAuth(ctx, false); !ok {
		return
	}

	var response []schemas.ViewStop
	if s.cachedJSON("catalog:stops", &response) {
		ctx.JSON(http.StatusOK, gin.H{"stops": response})
		return
	}

	var stops []model.Stop
	if err := s.DB.GetAllStops(&stops); err != nil {
		respondError(ctx, err)
		return
	}

	response = make([]schemas.ViewStop, 0, len(stops))
	for i := range stops {
		response = append(response, viewStop(&stops[i]))
	}
	s.cacheJSON("catalog:stops", response, catalogTTL)

	ctx.JSON(http.StatusOK, gin.H{"stops": response})
}

// ListRoutes returns every route (with ordered stops) in the catalogue.
// List every route (with ordered stops) in the catalogue
// @Description List every route (with ordered stops) in the catalogue
// @Tags Catalogue
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "Success"
// @Failure 400 {object} map[string]interface{} "Error"
// @Failure 401 {object} map[string]interface{} "Error"
// @Failure 500 {object} map[string]interface{} "Error"
// @Router /api/user/catalog/routes [get]
func (s *Service) ListRoutes(ctx *gin.Context) {
	if _, ok := s.requireAuth(ctx, false); !ok {
		return
	}

	var response []schemas.ViewRoute
	if s.cachedJSON("catalog:routes", &response) {
		ctx.JSON(http.StatusOK, gin.H{"routes": response})
		return
	}

	var routes []model.Route
	if err := s.DB.GetAllRoutes(&routes); err != nil {
		respondError(ctx, err)
		return
	}

	response = make([]schemas.ViewRoute, 0, len(routes))
	for i := range routes {
		response = append(response, viewRoute(&routes[i]))
	}
	s.cacheJSON("catalog:routes", response, catalogTTL)

	ctx.JSON(http.StatusOK, gin.H{"routes": response})
}

// GetRouteDetails returns one route with its ordered stops: ?route_id=...
// Get one route with its ordered stops
// @Description Get one route with its ordered stops
// @Tags Catalogue
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param route_id query string true "Route ID"
// @Success 200 {object} map[string]interface{} "Success"
// @Failure 400 {object} map[string]interface{} "Error"
// @Failure 401 {object} map[string]interface{} "Error"
// @Failure 404 {object} map[string]interface{} "Error"
// @Failure 500 {object} map[string]interface{} "Error"
// @Router /api/user/catalog/route [get]
func (s *Service) GetRouteDetails(ctx *gin.Context) {
	if _, ok := s.requireAuth(ctx, false); !ok {
		return
	}

	routeID := ctx.Query("route_id")
	if routeID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"msg": "route_id query parameter is required."})
		return
	}

	key := "catalog:route:" + routeID
	var cached schemas.ViewRoute
	if s.cachedJSON(key, &cached) {
		ctx.JSON(http.StatusOK, gin.H{"route": cached})
		return
	}

	var route model.Route
	if err := s.DB.FetchRoute(routeID, &route); err != nil {
		respondError(ctx, err)
		return
	}

	view := viewRoute(&route)
	s.cacheJSON(key, view, catalogTTL)

	ctx.JSON(http.StatusOK, gin.H{"route": view})
}
