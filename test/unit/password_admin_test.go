package unit

import (
	"net/http"
	"testing"
	"time"

	"BMS/model"
)

type msgResponse struct {
	Msg string `json:"msg"`
}

func wrongVariant(code string) string {
	if code[0] == '0' {
		return "1" + code[1:]
	}
	return "0" + code[1:]
}

func TestCreateAndDeleteAdmin(t *testing.T) {
	env := setupEnv(t)

	payload := map[string]any{
		"fullname": "Second Admin",
		"username": "admin2",
		"email":    "admin2@example.com",
		"password": "AdminPass123",
	}

	w := env.do(t, http.MethodPost, "/api/admin/create-admin", env.adminToken, payload)
	if w.Code != http.StatusCreated {
		t.Fatalf("create admin: got %d, body %s", w.Code, w.Body.String())
	}
	created := decode[struct {
		ID   string `json:"id"`
		User struct {
			Admin bool `json:"admin"`
		} `json:"user"`
	}](t, w)
	if created.ID == "" || !created.User.Admin {
		t.Fatalf("create admin response: %s", w.Body.String())
	}

	// Duplicate username/email is a conflict.
	w = env.do(t, http.MethodPost, "/api/admin/create-admin", env.adminToken, payload)
	if w.Code != http.StatusConflict {
		t.Fatalf("duplicate admin: got %d, body %s", w.Code, w.Body.String())
	}

	// Short passwords are rejected.
	w = env.do(t, http.MethodPost, "/api/admin/create-admin", env.adminToken, map[string]any{
		"fullname": "Weak Admin", "username": "admin3", "email": "admin3@example.com", "password": "short",
	})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("weak password admin: got %d, body %s", w.Code, w.Body.String())
	}

	// Regular users cannot create admins.
	w = env.do(t, http.MethodPost, "/api/admin/create-admin", env.userToken, payload)
	if w.Code != http.StatusForbidden {
		t.Fatalf("create admin as user: got %d, body %s", w.Code, w.Body.String())
	}

	// The new admin can actually log in and use admin endpoints.
	w = env.do(t, http.MethodPost, "/login", "", map[string]any{"username": "admin2", "password": "AdminPass123"})
	if w.Code != http.StatusOK {
		t.Fatalf("login as new admin: got %d, body %s", w.Code, w.Body.String())
	}
	admin2Token := decode[Token](t, w).Token
	w = env.do(t, http.MethodPost, "/api/admin/create-bus", admin2Token, map[string]any{"capacity": 10, "license": "TMP-1"})
	if w.Code != http.StatusCreated {
		t.Fatalf("new admin create-bus: got %d, body %s", w.Code, w.Body.String())
	}

	// You cannot delete yourself...
	w = env.do(t, http.MethodDelete, "/api/admin/del-admin", env.adminToken, map[string]any{"userid": env.adminID})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("delete self: got %d, body %s", w.Code, w.Body.String())
	}

	// ...or a non-admin user...
	w = env.do(t, http.MethodDelete, "/api/admin/del-admin", env.adminToken, map[string]any{"userid": env.userID})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("delete non-admin: got %d, body %s", w.Code, w.Body.String())
	}

	// ...but deleting the second admin works, and they can no longer log in.
	w = env.do(t, http.MethodDelete, "/api/admin/del-admin", env.adminToken, map[string]any{"userid": created.ID})
	if w.Code != http.StatusOK {
		t.Fatalf("delete admin: got %d, body %s", w.Code, w.Body.String())
	}
	w = env.do(t, http.MethodPost, "/login", "", map[string]any{"username": "admin2", "password": "AdminPass123"})
	if w.Code != http.StatusNotFound {
		t.Fatalf("login as deleted admin: got %d, body %s", w.Code, w.Body.String())
	}

	// Deleting again is a 404.
	w = env.do(t, http.MethodDelete, "/api/admin/del-admin", env.adminToken, map[string]any{"userid": created.ID})
	if w.Code != http.StatusNotFound {
		t.Fatalf("delete missing admin: got %d, body %s", w.Code, w.Body.String())
	}
}

func TestForgotPasswordFlow(t *testing.T) {
	env := setupEnv(t)

	// Step 1: request a code.
	w := env.do(t, http.MethodPost, "/forgot-password", "", map[string]any{"email": "rider@example.com"})
	if w.Code != http.StatusOK {
		t.Fatalf("forgot password: got %d, body %s", w.Code, w.Body.String())
	}
	genericMsg := decode[msgResponse](t, w).Msg

	code := env.mailer.codes["rider@example.com"]
	if len(code) != 6 {
		t.Fatalf("expected a 6-digit OTP to be mailed, got %q (all codes: %v)", code, env.mailer.codes)
	}

	// Unknown accounts get the identical response (no enumeration), and no mail.
	w = env.do(t, http.MethodPost, "/forgot-password", "", map[string]any{"email": "ghost@example.com"})
	if w.Code != http.StatusOK || decode[msgResponse](t, w).Msg != genericMsg {
		t.Fatalf("unknown account response differs: got %d, body %s", w.Code, w.Body.String())
	}
	if _, sent := env.mailer.codes["ghost@example.com"]; sent {
		t.Fatalf("OTP must not be sent for unknown accounts")
	}

	// Step 2: wrong code rejected, right code exchanged for a reset token.
	w = env.do(t, http.MethodPost, "/verify-reset-otp", "", map[string]any{"email": "rider@example.com", "otp": wrongVariant(code)})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("wrong OTP: got %d, body %s", w.Code, w.Body.String())
	}

	w = env.do(t, http.MethodPost, "/verify-reset-otp", "", map[string]any{"email": "rider@example.com", "otp": code})
	if w.Code != http.StatusOK {
		t.Fatalf("verify OTP: got %d, body %s", w.Code, w.Body.String())
	}
	resetToken := decode[struct {
		ResetToken string `json:"reset_token"`
	}](t, w).ResetToken
	if resetToken == "" {
		t.Fatalf("verify OTP returned no reset_token: %s", w.Body.String())
	}

	// The reset token is not a login token.
	w = env.do(t, http.MethodGet, "/api/user/inbox", resetToken, nil)
	if w.Code == http.StatusOK {
		t.Fatalf("reset token must not work as an auth token")
	}

	// Step 3: short password rejected (token not consumed), then a real reset.
	w = env.do(t, http.MethodPost, "/reset-password", "", map[string]any{"reset_token": resetToken, "password": "short"})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("short new password: got %d, body %s", w.Code, w.Body.String())
	}

	w = env.do(t, http.MethodPost, "/reset-password", "", map[string]any{"reset_token": resetToken, "password": "NewPassword123"})
	if w.Code != http.StatusOK {
		t.Fatalf("reset password: got %d, body %s", w.Code, w.Body.String())
	}

	// Old password no longer works; the new one does.
	w = env.do(t, http.MethodPost, "/login", "", map[string]any{"username": "rider1", "password": "Password1"})
	if w.Code != http.StatusNotFound {
		t.Fatalf("login with old password: got %d, body %s", w.Code, w.Body.String())
	}
	w = env.do(t, http.MethodPost, "/login", "", map[string]any{"username": "rider1", "password": "NewPassword123"})
	if w.Code != http.StatusOK {
		t.Fatalf("login with new password: got %d, body %s", w.Code, w.Body.String())
	}

	// The reset token is single-use.
	w = env.do(t, http.MethodPost, "/reset-password", "", map[string]any{"reset_token": resetToken, "password": "AnotherPass123"})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("replayed reset token: got %d, body %s", w.Code, w.Body.String())
	}
}

func TestOTPAttemptsAndCooldown(t *testing.T) {
	env := setupEnv(t)

	w := env.do(t, http.MethodPost, "/forgot-password", "", map[string]any{"email": "rider@example.com"})
	if w.Code != http.StatusOK {
		t.Fatalf("forgot password: got %d, body %s", w.Code, w.Body.String())
	}
	code := env.mailer.codes["rider@example.com"]

	// A second live code cannot be requested within the cooldown window.
	w = env.do(t, http.MethodPost, "/forgot-password", "", map[string]any{"email": "rider@example.com"})
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("cooldown: got %d, body %s", w.Code, w.Body.String())
	}

	// Five wrong attempts invalidate the code, even for the correct code afterwards.
	for i := 0; i < 5; i++ {
		w = env.do(t, http.MethodPost, "/verify-reset-otp", "", map[string]any{"email": "rider@example.com", "otp": wrongVariant(code)})
		if w.Code != http.StatusBadRequest {
			t.Fatalf("wrong attempt %d: got %d, body %s", i+1, w.Code, w.Body.String())
		}
	}
	w = env.do(t, http.MethodPost, "/verify-reset-otp", "", map[string]any{"email": "rider@example.com", "otp": code})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("correct code after lockout: got %d, body %s", w.Code, w.Body.String())
	}
}

func TestOTPExpiry(t *testing.T) {
	env := setupEnv(t)

	w := env.do(t, http.MethodPost, "/forgot-password", "", map[string]any{"email": "rider@example.com"})
	if w.Code != http.StatusOK {
		t.Fatalf("forgot password: got %d, body %s", w.Code, w.Body.String())
	}
	code := env.mailer.codes["rider@example.com"]

	// Force the code to be expired, as if 10 minutes had passed.
	if err := env.db.DB.Model(&model.PasswordResetOTP{}).
		Where("userid = ?", env.userID).
		Update("expires_at", time.Now().Add(-time.Minute)).Error; err != nil {
		t.Fatal(err)
	}

	w = env.do(t, http.MethodPost, "/verify-reset-otp", "", map[string]any{"email": "rider@example.com", "otp": code})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expired OTP: got %d, body %s", w.Code, w.Body.String())
	}
}
