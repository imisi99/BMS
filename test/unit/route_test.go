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
	sid         = ""
	rid         = ""
	stopPayload = map[string]any{
		"name": "Untitled",
		"long": 27.3475,
		"lat":  34.5757,
	}
	routePayload = map[string]any{
		"name":  "Untitled",
		"stops": []string{},
	}
)

func TestCreateStop(t *testing.T) {
	body, _ := json.Marshal(stopPayload)
	req, _ := http.NewRequest(http.MethodPost, "/api/stop/create", bytes.NewBuffer(body))

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestEditStop(t *testing.T) {
	payload := stopPayload
	payload["stopid"] = sid
	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest(http.MethodPut, "/api/stop/edit", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusAccepted, w.Code)
}

func TestDeleteStop(t *testing.T) {
	payload := map[string]any{"stopid": sid}
	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest(http.MethodDelete, "/api/stop/delete", bytes.NewBuffer(body))
	req.Header.Set("Authorization", "Bearer "+adminToken)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestCreateRoute(t *testing.T) {
	payload := routePayload
	payload["stops"] = []string{sid}
	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest(http.MethodPost, "/api/route/create", bytes.NewBuffer(body))
	req.Header.Set("Authorizatioin", "Bearer "+adminToken)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestEditRoute(t *testing.T) {
	payload := routePayload
	payload["routeid"] = rid
	payload["stops"] = []string{}
	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest(http.MethodPut, "/api/route/edit", bytes.NewBuffer(body))
	req.Header.Set("Authorization", "Bearer "+adminToken)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusAccepted, w.Code)
}

func TestDeleteRoute(t *testing.T) {
	payload := map[string]any{"routeid": rid}
	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest(http.MethodDelete, "/api/route/delete", bytes.NewBuffer(body))
	req.Header.Set("Authorization", "Bearer "+adminToken)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}
