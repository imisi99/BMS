package unit

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"BMS/core"
	"BMS/schemas"

	"github.com/alicebob/miniredis/v2"
)

func TestMemoryCache(t *testing.T) {
	c := core.NewMemoryCache()

	if _, ok := c.Get("missing"); ok {
		t.Fatalf("expected miss for unknown key")
	}

	c.Set("catalog:stops", []byte("v1"), time.Minute)
	if v, ok := c.Get("catalog:stops"); !ok || string(v) != "v1" {
		t.Fatalf("expected hit v1, got %q ok=%v", v, ok)
	}

	c.DeletePattern("catalog:*")
	if _, ok := c.Get("catalog:stops"); ok {
		t.Fatalf("expected miss after DeletePattern")
	}

	c.Set("short", []byte("x"), 10*time.Millisecond)
	time.Sleep(20 * time.Millisecond)
	if _, ok := c.Get("short"); ok {
		t.Fatalf("expected miss after TTL expiry")
	}
}

func TestRedisCache(t *testing.T) {
	s := miniredis.RunT(t)

	c := core.NewRedisCache(s.Addr(), "", 0)
	if err := c.Ping(); err != nil {
		t.Fatalf("ping: %v", err)
	}

	c.Set("catalog:stops", []byte("stops"), time.Minute)
	c.Set("catalog:routes", []byte("routes"), time.Minute)
	c.Set("ride:abc", []byte("ride"), time.Minute)

	if v, ok := c.Get("catalog:stops"); !ok || string(v) != "stops" {
		t.Fatalf("expected redis hit, got %q ok=%v", v, ok)
	}

	c.DeletePattern("catalog:*")

	if _, ok := c.Get("catalog:stops"); ok {
		t.Fatalf("catalog:stops should have been evicted")
	}
	if _, ok := c.Get("catalog:routes"); ok {
		t.Fatalf("catalog:routes should have been evicted")
	}
	if v, ok := c.Get("ride:abc"); !ok || string(v) != "ride" {
		t.Fatalf("ride:abc should survive catalog eviction, got %q ok=%v", v, ok)
	}
}

func TestCatalogCacheInvalidation(t *testing.T) {
	env := setupEnv(t)

	// Populate the cache.
	w := env.do(t, http.MethodGet, "/api/user/catalog/stops", env.userToken, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("catalog stops: got %d, body %s", w.Code, w.Body.String())
	}
	stops := decode[struct {
		Stops []schemas.ViewStop `json:"stops"`
	}](t, w)
	if len(stops.Stops) != 3 {
		t.Fatalf("expected 3 seeded stops, got %+v", stops.Stops)
	}

	// Creating a stop must invalidate the cached catalogue.
	w = env.do(t, http.MethodPost, "/api/admin/create-stop", env.adminToken, map[string]any{
		"name": "Cached Stop", "long": 3.9, "lat": 6.9,
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("create stop: got %d, body %s", w.Code, w.Body.String())
	}

	w = env.do(t, http.MethodGet, "/api/user/catalog/stops", env.userToken, nil)
	stops = decode[struct {
		Stops []schemas.ViewStop `json:"stops"`
	}](t, w)
	found := false
	for _, s := range stops.Stops {
		if s.Name == "Cached Stop" {
			found = true
		}
	}
	if !found {
		t.Fatalf("new stop not visible after creation (stale cache?): %+v", stops.Stops)
	}
}

func TestRideCacheInvalidation(t *testing.T) {
	env := setupEnv(t)
	rideID := createRide(t, env)

	// Populate the single-ride cache entry.
	w := env.do(t, http.MethodGet, fmt.Sprintf("/api/user/ride?ride_id=%s", rideID), env.userToken, nil)
	ride := decode[struct {
		Ride schemas.ViewRide `json:"ride"`
	}](t, w).Ride
	if ride.Available != 40 {
		t.Fatalf("expected 40 available, got %+v", ride)
	}

	// A telemetry update must invalidate the cached ride immediately.
	w = env.do(t, http.MethodPut, "/api/admin/update-ride", env.adminToken, map[string]any{
		"rideid": rideID, "capacity": 7, "longitude": 3.25, "latitude": 6.25, "nextstopid": env.stop2ID,
	})
	if w.Code != http.StatusAccepted {
		t.Fatalf("update ride: got %d, body %s", w.Code, w.Body.String())
	}

	w = env.do(t, http.MethodGet, fmt.Sprintf("/api/user/ride?ride_id=%s", rideID), env.userToken, nil)
	ride = decode[struct {
		Ride schemas.ViewRide `json:"ride"`
	}](t, w).Ride
	if ride.Available != 33 || ride.NextStop != "Stop2" {
		t.Fatalf("stale ride cache after update: %+v", ride)
	}
}
