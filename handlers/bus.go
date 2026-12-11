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
