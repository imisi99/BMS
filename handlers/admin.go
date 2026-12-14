package handlers

import (
	"errors"
	"net/http"

	"BMS/core"
	"BMS/model"
	"BMS/schemas"

	"github.com/gin-gonic/gin"
)

// CreateAdmin creates a new administrator account (admin only).
//
// @Summary Create an admin account (admin only)
// @Description Creates a new user with the admin flag set. Password must be at least 8 characters.
// @Tags Admin · Accounts
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param payload body schemas.CreateAdmin true "New admin details"
// @Success 201 {object} map[string]interface{} "Success"
// @Failure 400 {object} map[string]interface{} "Error"
// @Failure 401 {object} map[string]interface{} "Error"
// @Failure 403 {object} map[string]interface{} "Error"
// @Failure 409 {object} map[string]interface{} "Error"
// @Failure 422 {object} map[string]interface{} "Error"
// @Failure 500 {object} map[string]interface{} "Error"
// @Router /api/admin/create-admin [post]
func (s *Service) CreateAdmin(ctx *gin.Context) {
	if _, ok := s.requireAuth(ctx, true); !ok {
		return
	}

	var payload schemas.CreateAdmin
	if err := ctx.BindJSON(&payload); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{"msg": "Failed to parse payload."})
		return
	}

	if len(payload.Password) < 8 {
		ctx.JSON(http.StatusBadRequest, gin.H{"msg": "Password must be at least 8 characters long."})
		return
	}

	var existing model.User
	if err := s.DB.VerifyUser(&existing, payload.UserName); err == nil {
		ctx.JSON(http.StatusConflict, gin.H{"msg": "Username already taken."})
		return
	}
	if err := s.DB.VerifyUser(&existing, payload.Email); err == nil {
		ctx.JSON(http.StatusConflict, gin.H{"msg": "Email already registered."})
		return
	}

	hashed, err := s.HashPassword(payload.Password)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"msg": "Failed to hash password."})
		return
	}

	admin := model.User{
		FullName: payload.FullName,
		UserName: payload.UserName,
		Email:    payload.Email,
		Password: hashed,
		Admin:    true,
	}
	if err := s.DB.AddUser(&admin); err != nil {
		respondError(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"msg":  "Admin created successfully.",
		"id":   admin.ID,
		"user": schemas.AdminView{ID: admin.ID, FullName: admin.FullName, UserName: admin.UserName, Email: admin.Email, Admin: true},
	})
}

// DeleteAdmin deletes an administrator account (admin only).
//
// @Summary Delete an admin account (admin only)
// @Description Deletes the admin with the given user ID. You cannot delete your own account, a non-admin user, or the last remaining admin.
// @Tags Admin · Accounts
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param payload body schemas.DeleteAdmin true "Admin user ID to delete"
// @Success 200 {object} map[string]interface{} "Success"
// @Failure 400 {object} map[string]interface{} "Error"
// @Failure 401 {object} map[string]interface{} "Error"
// @Failure 403 {object} map[string]interface{} "Error"
// @Failure 404 {object} map[string]interface{} "Error"
// @Failure 422 {object} map[string]interface{} "Error"
// @Failure 500 {object} map[string]interface{} "Error"
// @Router /api/admin/del-admin [delete]
func (s *Service) DeleteAdmin(ctx *gin.Context) {
	uid, ok := s.requireAuth(ctx, true)
	if !ok {
		return
	}

	var payload schemas.DeleteAdmin
	if err := ctx.BindJSON(&payload); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{"msg": "Failed to parse payload."})
		return
	}

	if payload.UserID == uid {
		ctx.JSON(http.StatusBadRequest, gin.H{"msg": "You cannot delete your own admin account."})
		return
	}

	var target model.User
	if err := s.DB.FetchUser(payload.UserID, &target); err != nil {
		respondError(ctx, err)
		return
	}
	if !target.Admin {
		ctx.JSON(http.StatusBadRequest, gin.H{"msg": "That user is not an admin. Use a regular user deletion flow instead."})
		return
	}

	count, err := s.DB.CountAdmins()
	if err != nil {
		respondError(ctx, err)
		return
	}
	if count <= 1 {
		ctx.JSON(http.StatusBadRequest, gin.H{"msg": "Cannot delete the last remaining admin."})
		return
	}

	if err := s.DB.DeleteUser(payload.UserID); err != nil {
		var cm *core.CustomError
		if errors.As(err, &cm) {
			ctx.JSON(cm.Code, gin.H{"msg": cm.Message})
			return
		}
		respondError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"msg": "Admin deleted successfully."})
}
