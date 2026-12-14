package handlers

import (
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	"BMS/core"
	"BMS/model"
	"BMS/schemas"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	JWTSecret  = os.Getenv("JWTSecret")
	JWTExpiry  = time.Hour * 24
	JWTRExpiry = time.Minute * 5
)

type JWTClaims struct {
	UserID  string `json:"user_id"`
	Purpose string `json:"purpose"`
	Admin   bool   `json:"admin"`
	jwt.RegisteredClaims
}

// respondError writes err as a JSON error, unwrapping core.CustomError.
func respondError(ctx *gin.Context, err error) {
	var cm *core.CustomError
	if errors.As(err, &cm) {
		ctx.JSON(cm.Code, gin.H{"msg": cm.Message})
		return
	}
	ctx.JSON(http.StatusInternalServerError, gin.H{"msg": "server error."})
}

// requireAuth verifies the JWT claims set by Authentication middleware.
// When admin is true the caller must also hold the admin claim.
func (s *Service) requireAuth(ctx *gin.Context, admin bool) (string, bool) {
	uid := ctx.GetString("userID")
	purpose := ctx.GetString("purpose")
	var err error
	if admin {
		err = s.VerifyAdminAuth(uid, purpose, ctx.GetBool("admin"))
	} else {
		err = s.VerifyAuth(uid, purpose)
	}
	if err != nil {
		respondError(ctx, err)
		return "", false
	}
	return uid, true
}

func (s *Service) HashPassword(password string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(hashed), err
}

func (s *Service) VerifyPassword(password, hashPassword string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashPassword), []byte(password))
}

func (s *Service) GenerateJWT(userID, purpose string, admin bool, expiry time.Duration) (string, error) {
	claims := JWTClaims{
		UserID:  userID,
		Purpose: purpose,
		Admin:   admin,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(JWTSecret))
}

// GenerateResetToken issues the short-lived, single-purpose JWT exchanged
// for a verified OTP. Its ID (jti) is the password-reset OTP row ID, which
// the reset endpoint checks and consumes so the token can be used only once.
func (s *Service) GenerateResetToken(userID, otpID string) (string, error) {
	claims := JWTClaims{
		UserID:  userID,
		Purpose: "password-reset",
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        otpID,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(JWTRExpiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(JWTSecret))
}

func (s *Service) VerifyJWT(tokenString string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, &core.CustomError{Code: http.StatusBadRequest, Message: "Invalid token!"}
		}
		return []byte(JWTSecret), nil
	})
	if err != nil || !token.Valid {
		return nil, &core.CustomError{Code: http.StatusBadRequest, Message: "Invalid token!"}
	}

	payload, ok := token.Claims.(*JWTClaims)
	if !ok {
		return nil, &core.CustomError{Code: http.StatusBadRequest, Message: "Invalid token!"}
	}

	return payload, nil
}

func (s *Service) Authorization(payload schemas.VerifyUser) (string, error) {
	var user model.User
	if err := s.DB.VerifyUser(&user, payload.UserName); err != nil {
		return "", err
	}

	if err := s.VerifyPassword(payload.Password, user.Password); err != nil {
		return "", &core.CustomError{Code: http.StatusNotFound, Message: "Invalid username or password."}
	}

	token, err := s.GenerateJWT(user.ID, "login", user.Admin, JWTExpiry)
	if err != nil {
		return "", &core.CustomError{Code: http.StatusInternalServerError, Message: "Failed to generate token."}
	}

	return token, nil
}

func (s *Service) Authentication() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authHeader := ctx.GetHeader("Authorization")
		if authHeader == "" {
			ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"msg": "Authorization header missing"})
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"msg": "Bearer token not in auth header."})
			return
		}

		payload, err := s.VerifyJWT(parts[1])
		if err != nil {
			var cm *core.CustomError
			if errors.As(err, &cm) {
				ctx.AbortWithStatusJSON(cm.Code, gin.H{"msg": cm.Message})
			} else {
				ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"msg": "Invalid token!"})
			}
			return
		}

		ctx.Set("userID", payload.UserID)
		ctx.Set("purpose", payload.Purpose)
		ctx.Set("admin", payload.Admin)

		ctx.Next()
	}
}

func (s *Service) VerifyAuth(uid, purpose string) error {
	if uuid.Validate(uid) != nil {
		return &core.CustomError{Code: http.StatusBadRequest, Message: "Invalid user id."}
	}

	if purpose != "login" {
		return &core.CustomError{Code: http.StatusBadRequest, Message: "Invalid purpose."}
	}
	return nil
}

func (s *Service) VerifyAdminAuth(uid, purpose string, admin bool) error {
	if uuid.Validate(uid) != nil {
		return &core.CustomError{Code: http.StatusBadRequest, Message: "Invalid user id."}
	}

	if purpose != "login" {
		return &core.CustomError{Code: http.StatusBadRequest, Message: "Invalid purpose."}
	}
	if !admin {
		return &core.CustomError{Code: http.StatusForbidden, Message: "Admin access needed."}
	}
	return nil
}
