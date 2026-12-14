package handlers

import (
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"time"

	"BMS/core"
	"BMS/model"
	"BMS/schemas"

	"github.com/gin-gonic/gin"
)

const (
	otpExpiry   = 10 * time.Minute
	otpMaxTries = 5
	otpCooldown = time.Minute
)

func generateOTP() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

func invalidCode(ctx *gin.Context) {
	ctx.JSON(http.StatusBadRequest, gin.H{"msg": "Invalid or expired code."})
}

// RequestPasswordReset (forgot password, step 1)
//
// @Summary Request a password reset code (forgot password step 1)
// @Description Emails a 6-digit one-time code to the account's email address. Always returns the same message whether or not an account exists, to avoid account enumeration. Codes expire after 10 minutes; only the newest code is valid.
// @Tags Auth
// @Accept json
// @Produce json
// @Param payload body schemas.ForgotPassword true "Email (or username) of the account"
// @Success 200 {object} map[string]interface{} "Success"
// @Failure 400 {object} map[string]interface{} "Error"
// @Failure 422 {object} map[string]interface{} "Error"
// @Failure 429 {object} map[string]interface{} "Error"
// @Failure 500 {object} map[string]interface{} "Error"
// @Router /forgot-password [post]
func (s *Service) RequestPasswordReset(ctx *gin.Context) {
	var payload schemas.ForgotPassword
	if err := ctx.BindJSON(&payload); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{"msg": "Failed to parse payload."})
		return
	}

	// Unknown accounts get exactly the same response as known ones.
	genericOK := func() {
		ctx.JSON(http.StatusOK, gin.H{"msg": "If an account exists for that email, a password reset code has been sent."})
	}

	var user model.User
	if err := s.DB.VerifyUser(&user, payload.Email); err != nil {
		var cm *core.CustomError
		if errors.As(err, &cm) && cm.Code == http.StatusNotFound {
			genericOK()
			return
		}
		respondError(ctx, err)
		return
	}

	// Cooldown: don't issue a second live code within a minute.
	var latest model.PasswordResetOTP
	if err := s.DB.FetchLatestPasswordResetOTP(user.ID, &latest); err == nil {
		if !latest.Used && time.Now().Before(latest.ExpiresAt) && time.Since(latest.CreatedAt) < otpCooldown {
			respondError(ctx, &core.CustomError{Code: http.StatusTooManyRequests, Message: "A reset code was just sent. Please wait a minute before requesting another."})
			return
		}
	}

	code, err := generateOTP()
	if err != nil {
		respondError(ctx, &core.CustomError{Code: http.StatusInternalServerError, Message: "Failed to generate reset code."})
		return
	}

	otp := &model.PasswordResetOTP{
		UserID:    user.ID,
		Email:     user.Email,
		CodeHash:  core.HashOTP(code),
		ExpiresAt: time.Now().Add(otpExpiry),
	}
	if err := s.DB.CreatePasswordResetOTP(otp); err != nil {
		respondError(ctx, err)
		return
	}

	mailer := s.Mailer
	if mailer == nil {
		mailer = core.NewMailerFromEnv()
	}
	if err := mailer.SendPasswordReset(user.Email, code); err != nil {
		_ = s.DB.UpdatePasswordResetOTP(otp.ID, map[string]any{"used": true})
		respondError(ctx, &core.CustomError{Code: http.StatusBadGateway, Message: "Failed to send the reset code. Please try again later."})
		return
	}

	genericOK()
}

// VerifyResetOTP (forgot password, step 2)
//
// @Summary Verify a password reset code (forgot password step 2)
// @Description Exchanges a valid, unexpired code for a short-lived single-use reset token. Wrong codes count toward a 5-attempt limit, after which the code is invalidated.
// @Tags Auth
// @Accept json
// @Produce json
// @Param payload body schemas.VerifyResetOTP true "Email and the 6-digit code"
// @Success 200 {object} map[string]interface{} "Returns reset_token"
// @Failure 400 {object} map[string]interface{} "Error"
// @Failure 422 {object} map[string]interface{} "Error"
// @Failure 500 {object} map[string]interface{} "Error"
// @Router /verify-reset-otp [post]
func (s *Service) VerifyResetOTP(ctx *gin.Context) {
	var payload schemas.VerifyResetOTP
	if err := ctx.BindJSON(&payload); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{"msg": "Failed to parse payload."})
		return
	}

	var user model.User
	if err := s.DB.VerifyUser(&user, payload.Email); err != nil {
		var cm *core.CustomError
		if errors.As(err, &cm) && cm.Code == http.StatusNotFound {
			invalidCode(ctx)
			return
		}
		respondError(ctx, err)
		return
	}

	var otp model.PasswordResetOTP
	if err := s.DB.FetchLatestPasswordResetOTP(user.ID, &otp); err != nil {
		var cm *core.CustomError
		if errors.As(err, &cm) && cm.Code == http.StatusNotFound {
			invalidCode(ctx)
			return
		}
		respondError(ctx, err)
		return
	}

	if otp.Used || time.Now().After(otp.ExpiresAt) {
		invalidCode(ctx)
		return
	}
	if otp.Attempts >= otpMaxTries {
		_ = s.DB.UpdatePasswordResetOTP(otp.ID, map[string]any{"used": true})
		invalidCode(ctx)
		return
	}

	if subtle.ConstantTimeCompare([]byte(core.HashOTP(payload.OTP)), []byte(otp.CodeHash)) != 1 {
		attempts := otp.Attempts + 1
		updates := map[string]any{"attempts": attempts}
		if attempts >= otpMaxTries {
			updates["used"] = true
		}
		_ = s.DB.UpdatePasswordResetOTP(otp.ID, updates)
		invalidCode(ctx)
		return
	}

	if err := s.DB.UpdatePasswordResetOTP(otp.ID, map[string]any{"verified": true}); err != nil {
		respondError(ctx, err)
		return
	}

	token, err := s.GenerateResetToken(user.ID, otp.ID)
	if err != nil {
		respondError(ctx, &core.CustomError{Code: http.StatusInternalServerError, Message: "Failed to generate reset token."})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"msg":         "Code verified. Use the reset token to set a new password.",
		"reset_token": token,
		"expires_in":  int(JWTRExpiry.Seconds()),
	})
}

// ResetPassword (forgot password, step 3)
//
// @Summary Set a new password with a reset token (forgot password step 3)
// @Description Consumes the single-use reset token from /verify-reset-otp and sets the account's new password (minimum 8 characters).
// @Tags Auth
// @Accept json
// @Produce json
// @Param payload body schemas.ResetPassword true "Reset token and new password"
// @Success 200 {object} map[string]interface{} "Success"
// @Failure 400 {object} map[string]interface{} "Error"
// @Failure 422 {object} map[string]interface{} "Error"
// @Failure 500 {object} map[string]interface{} "Error"
// @Router /reset-password [post]
func (s *Service) ResetPassword(ctx *gin.Context) {
	var payload schemas.ResetPassword
	if err := ctx.BindJSON(&payload); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{"msg": "Failed to parse payload."})
		return
	}

	if len(payload.Password) < 8 {
		ctx.JSON(http.StatusBadRequest, gin.H{"msg": "Password must be at least 8 characters long."})
		return
	}

	claims, err := s.VerifyJWT(payload.ResetToken)
	if err != nil {
		respondError(ctx, err)
		return
	}
	if claims.Purpose != "password-reset" || claims.ID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"msg": "Invalid reset token."})
		return
	}

	var otp model.PasswordResetOTP
	if err := s.DB.FetchPasswordResetOTPByID(claims.ID, &otp); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"msg": "Invalid reset token."})
		return
	}
	if otp.UserID != claims.UserID || !otp.Verified || otp.Used || time.Now().After(otp.ExpiresAt) {
		ctx.JSON(http.StatusBadRequest, gin.H{"msg": "Invalid or expired reset token."})
		return
	}

	hashed, err := s.HashPassword(payload.Password)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"msg": "Failed to hash password."})
		return
	}

	if err := s.DB.UpdateUserPassword(claims.UserID, hashed); err != nil {
		respondError(ctx, err)
		return
	}

	// Consume the code/token so neither can be replayed.
	_ = s.DB.UpdatePasswordResetOTP(otp.ID, map[string]any{"used": true})

	ctx.JSON(http.StatusOK, gin.H{"msg": "Password changed successfully. Please log in with your new password."})
}
