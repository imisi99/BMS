package unit

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

var (
	tokenString = ""
	userToken   = ""
	token       Token
)

func TestAddUser(t *testing.T) {
	body, _ := json.Marshal(map[string]string{
		"fullname": "John David",
		"username": "Johnny23.",
		"email":    "johndavid@gmail.com",
		"password": "JohnDavid",
	})

	req, _ := http.NewRequest(http.MethodPost, "/api/user/create", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "User created successfully", w.Body.String())
	assert.Equal(t, "token", w.Body.String())
}

func TestVerifyUser(t *testing.T) {
	body, _ := json.Marshal(map[string]string{
		"username": "Johnny23",
		"password": "JohnDavid",
	})

	req, _ := http.NewRequest(http.MethodPost, "/api/user/verify", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "token", w.Body.String())

	_ = json.Unmarshal(w.Body.Bytes(), &token)
	userToken = token.Token
}

func TestVerifyUserFail(t *testing.T) {
	body, _ := json.Marshal(map[string]string{
		"username": "Johnny23",
		"password": "JohnDavid.",
	})

	req, _ := http.NewRequest(http.MethodPost, "/api/user/verify", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.Equal(t, "Invalid", w.Body.String())
}

func TestSaveRoute(t *testing.T) {
	body, _ := json.Marshal(map[string]string{
		"routeid": roid,
	})

	req, _ := http.NewRequest(http.MethodPut, "/api/user/save-route", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+userToken)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "Route saved successfully", w.Body.String())
}

func TestSaveStop(t *testing.T) {
	body, _ := json.Marshal(map[string]string{
		"stopid": sid,
	})

	req, _ := http.NewRequest(http.MethodPut, "/api/user/save-stop", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+userToken)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "Stop saved successfully", w.Body.String())
}

func TestGetRoutes(t *testing.T) {
	req, _ := http.NewRequest(http.MethodGet, "/api/user/get-routes", nil)
	req.Header.Set("Authorization", "Bearer "+userToken)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, roid, w.Body.String())
}

func TestGetStops(t *testing.T) {
	req, _ := http.NewRequest(http.MethodGet, "/api/user/get-stops", nil)
	req.Header.Set("Authorization", "Bearer "+userToken)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, sid1, w.Body.String())
}

func TestRemoveRoute(t *testing.T) {
	body, _ := json.Marshal(map[string]string{
		"routeid": roid,
	})

	req, _ := http.NewRequest(http.MethodDelete, "/api/user/rem-route", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+userToken)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestRemoveStop(t *testing.T) {
	body, _ := json.Marshal(map[string]string{
		"stopid": sid1,
	})

	req, _ := http.NewRequest(http.MethodDelete, "/api/user/rem-stop", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+userToken)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestSendNotification(t *testing.T) {
	body, _ := json.Marshal(v any)
}

func TestFetchInbox(t *testing.T) {
	req, _ := http.NewRequest(http.MethodGet, "/api/user/inbox", nil)
	req.Header.Set("Authorization", "Bearer "+userToken)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestDeleteMsg(t *testing.T) {
	body, _ := json.Marshal(map[string]string{
		"msgid": msgid,
	})

	req, _ := http.NewRequest(http.MethodDelete, "/api/user/del-msg", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+userToken)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}
