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
	rideid      = ""
	rider       = ""
	ridePayload = map[string]any{
		"busid":   "",
		"routeid": rid,
		"riderid": rider,
	}
)

func TestCreateRide(t *testing.T) {
	body, _ := json.Marshal(ridePayload)

	req, _ := http.NewRequest(http.MethodPost, "/api/ride/create", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestUpdateRide(t *testing.T) {
	payload := map[string]any{
		"rideid":    rideid,
		"capacity":  10,
		"longitude": 345.4373,
		"latitude":  247.475,
	}

	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest(http.MethodPut, "/api/ride/update", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusAccepted, w.Code)
}

func TestGetRide(t *testing.T) {
	payload := map[string]any{"rideid": rideid}
	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest(http.MethodGet, "/api/ride", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+userToken)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestFindRideByRoute(t *testing.T) {
	payload := map[string]any{"routeid": rid}
	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest(http.MethodGet, "/api/ride/find/route", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+userToken)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestFindRoutesByStops(t *testing.T) {
	payload := map[string]any{"start": "", "stop": ""}
	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest(http.MethodGet, "/api/ride/find/stops", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+userToken)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}
