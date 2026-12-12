package handlers

import (
	"net/http"

	"BMS/model"
	"BMS/schemas"

	"github.com/gin-gonic/gin"
)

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

	ctx.JSON(http.StatusCreated, gin.H{"msg": "Bus created successfully.", "id": bus.ID})
}

// ListBuses returns every bus in the catalogue.
func (s *Service) ListBuses(ctx *gin.Context) {
	if _, ok := s.requireAuth(ctx, false); !ok {
		return
	}

	var buses []model.Bus
	if err := s.DB.GetAllBuses(&buses); err != nil {
		respondError(ctx, err)
		return
	}

	response := make([]schemas.BusView, 0, len(buses))
	for _, bus := range buses {
		response = append(response, schemas.BusView{ID: bus.ID, Capacity: bus.Capacity, License: bus.License})
	}

	ctx.JSON(http.StatusOK, gin.H{"buses": response})
}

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

	ctx.JSON(http.StatusOK, gin.H{"msg": "Bus deleted successfully."})
}
