package handlers

import (
	"net/http"

	"BMS/core"
	"BMS/model"
	"BMS/schemas"

	"github.com/gin-gonic/gin"
)

func (s *Service) CreateBus(ctx *gin.Context) {
	uid := ctx.GetString("userID")
	purpose := ctx.GetString("purpose")
	admin := ctx.GetBool("admin")
	if err := s.VerifyAdminAuth(uid, purpose, admin); err != nil {
		cm := err.(*core.CustomError)
		ctx.JSON(cm.Code, gin.H{"msg": cm.Message})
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
		cm := err.(*core.CustomError)
		ctx.JSON(cm.Code, gin.H{"msg": cm.Message})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"msg": "Bus created successfully.", "id": bus.ID})
}

func (s *Service) DeleteBus(ctx *gin.Context) {
	uid := ctx.GetString("userID")
	purpose := ctx.GetString("purpose")
	admin := ctx.GetBool("admin")
	if err := s.VerifyAdminAuth(uid, purpose, admin); err != nil {
		cm := err.(*core.CustomError)
		ctx.JSON(cm.Code, gin.H{"msg": cm.Message})
		return
	}
}
