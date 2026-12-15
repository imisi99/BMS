package handlers

import (
	"net/http"

	"BMS/model"
	"BMS/schemas"

	"github.com/gin-gonic/gin"
)

// Create a bus (admin only)
// @Description Create a bus (admin only)
// @Tags Admin · Buses
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param payload body schemas.CreateBus true "Request payload"
// @Success 201 {object} map[string]interface{} "Success"
// @Failure 400 {object} map[string]interface{} "Error"
// @Failure 401 {object} map[string]interface{} "Error"
// @Failure 403 {object} map[string]interface{} "Error"
// @Failure 422 {object} map[string]interface{} "Error"
// @Failure 500 {object} map[string]interface{} "Error"
// @Router /api/admin/create-bus [post]
func (s *Service) CreateBus(ctx *gin.Context) {
	if _, ok := s.requireAuth(ctx, true); !ok {
		return
	}

	var payload schemas.CreateBus
	if err := ctx.BindJSON(&payload); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{"msg": "Failed to parse payload."})
		return
	}

	bus := model.Bus{
		Capacity: payload.Capacity,
		License:  payload.License,
	}

	if err := s.DB.AddBus(&bus); err != nil {
		respondError(ctx, err)
		return
	}

	s.invalidateCache()
	ctx.JSON(http.StatusCreated, gin.H{"msg": "Bus created successfully.", "id": bus.ID})
}

// ListBuses returns every bus in the catalogue.
// List every bus in the catalogue
// @Description List every bus in the catalogue
// @Tags Catalogue
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "Success"
// @Failure 400 {object} map[string]interface{} "Error"
// @Failure 401 {object} map[string]interface{} "Error"
// @Failure 500 {object} map[string]interface{} "Error"
// @Router /api/user/catalog/buses [get]
func (s *Service) ListBuses(ctx *gin.Context) {
	if _, ok := s.requireAuth(ctx, false); !ok {
		return
	}

	var response []schemas.BusView
	if s.cachedJSON("catalog:buses", &response) {
		ctx.JSON(http.StatusOK, gin.H{"buses": response})
		return
	}

	var buses []model.Bus
	if err := s.DB.GetAllBuses(&buses); err != nil {
		respondError(ctx, err)
		return
	}

	response = make([]schemas.BusView, 0, len(buses))
	for _, bus := range buses {
		response = append(response, schemas.BusView{ID: bus.ID, Capacity: bus.Capacity, License: bus.License})
	}
	s.cacheJSON("catalog:buses", response, catalogTTL)

	ctx.JSON(http.StatusOK, gin.H{"buses": response})
}

// Delete a bus (admin only)
// @Description Delete a bus (admin only)
// @Tags Admin · Buses
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param payload body schemas.DeleteBus true "Request payload"
// @Success 200 {object} map[string]interface{} "Success"
// @Failure 400 {object} map[string]interface{} "Error"
// @Failure 401 {object} map[string]interface{} "Error"
// @Failure 500 {object} map[string]interface{} "Error"
// @Router /api/admin/del-bus [delete]
func (s *Service) DeleteBus(ctx *gin.Context) {
	if _, ok := s.requireAuth(ctx, true); !ok {
		return
	}

	var payload schemas.DeleteBus
	if err := ctx.BindJSON(&payload); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{"msg": "Failed to parse payload."})
		return
	}

	if err := s.DB.DeleteBus(payload.BusID); err != nil {
		respondError(ctx, err)
		return
	}

	s.invalidateCache()
	ctx.JSON(http.StatusOK, gin.H{"msg": "Bus deleted successfully."})
}
