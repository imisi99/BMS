package unit

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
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
		"routeid": routeid,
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
		"stopid": stopid,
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
	assert.Equal(t, routeid, w.Body.String())
}

func TestGetStops(t *testing.T) {
	req, _ := http.NewRequest(http.MethodGet, "/api/user/get-stops", nil)
	req.Header.Set("Authorization", "Bearer "+userToken)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, stopid, w.Body.String())
}

func TestRemoveRoute(t *testing.T) {
	body, _ := json.Marshal(map[string]string{
		"routeid": routeid,
	})

	req, _ := http.NewRequest(http.MethodDelete, "/api/user/rem-route", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+userToken)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestRemoveRoute(t *testing.T) {
	body, _ := json.Marshal(map[string]string{
		"stopid": stopid,
	})

	req, _ := http.NewRequest(http.MethodDelete, "/api/user/rem-stop", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+userToken)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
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
