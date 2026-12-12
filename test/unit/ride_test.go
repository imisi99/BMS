package unit

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"BMS/schemas"
)

type ridesResponse struct {
	Rides []schemas.FindRidesRespsonse `json:"rides"`
}

func createRide(t *testing.T, env *testEnv) string {
	t.Helper()
	w := env.do(t, http.MethodPost, "/api/admin/create-ride", env.adminToken, map[string]any{
		"busid":   env.busID,
		"routeid": env.routeID,
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("create ride: got %d, body %s", w.Code, w.Body.String())
	}
	id := decode[struct {
		ID string `json:"id"`
	}](t, w).ID
	if id == "" {
		t.Fatalf("create ride: no id returned")
	}
	return id
}

func TestCreateRide(t *testing.T) {
	env := setupEnv(t)
	rideID := createRide(t, env)

	// A fresh ride starts at the route's first stop with all seats free.
	w := env.do(t, http.MethodGet, fmt.Sprintf("/api/user/ride?ride_id=%s", rideID), env.userToken, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("get ride: got %d, body %s", w.Code, w.Body.String())
	}
	ride := decode[struct {
		Ride schemas.ViewRide `json:"ride"`
	}](t, w).Ride
	if ride.RideID != rideID || ride.RouteID != env.routeID || ride.RouteName != "Route1" {
		t.Fatalf("ride identity: %+v", ride)
	}
	if ride.NextStopID != env.stop1ID || ride.NextStop != "Stop1" {
		t.Fatalf("ride should start at first stop: %+v", ride)
	}
	if ride.Available != 40 || ride.BusCapacity != 40 {
		t.Fatalf("ride availability: %+v", ride)
	}
}

func TestCreateAndDeleteBus(t *testing.T) {
	env := setupEnv(t)

	w := env.do(t, http.MethodPost, "/api/admin/create-bus", env.adminToken, map[string]any{
		"capacity": 25, "license": "XYZ-789",
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("create bus: got %d, body %s", w.Code, w.Body.String())
	}
	busID := decode[struct {
		ID string `json:"id"`
	}](t, w).ID
	if busID == "" {
		t.Fatalf("create bus: no id returned")
	}

	// Regular users cannot create buses.
	w = env.do(t, http.MethodPost, "/api/admin/create-bus", env.userToken, map[string]any{
		"capacity": 25, "license": "XYZ-789",
	})
	if w.Code != http.StatusForbidden {
		t.Fatalf("create bus as user: got %d, body %s", w.Code, w.Body.String())
	}

	w = env.do(t, http.MethodDelete, "/api/admin/del-bus", env.adminToken, map[string]any{"busid": busID})
	if w.Code != http.StatusOK {
		t.Fatalf("delete bus: got %d, body %s", w.Code, w.Body.String())
	}
	w = env.do(t, http.MethodDelete, "/api/admin/del-bus", env.adminToken, map[string]any{"busid": busID})
	if w.Code != http.StatusNotFound {
		t.Fatalf("delete missing bus: got %d, body %s", w.Code, w.Body.String())
	}
}

func TestUpdateRide(t *testing.T) {
	env := setupEnv(t)
	rideID := createRide(t, env)

	w := env.do(t, http.MethodPut, "/api/admin/update-ride", env.adminToken, map[string]any{
		"rideid": rideID, "capacity": 5, "longitude": 3.35, "latitude": 6.35, "nextstopid": env.stop2ID,
	})
	if w.Code != http.StatusAccepted {
		t.Fatalf("update ride: got %d, body %s", w.Code, w.Body.String())
	}

	w = env.do(t, http.MethodGet, fmt.Sprintf("/api/user/ride?ride_id=%s", rideID), env.userToken, nil)
	ride := decode[struct {
		Ride schemas.ViewRide `json:"ride"`
	}](t, w).Ride
	if ride.Available != 35 {
		t.Fatalf("available after update: got %d, want 35 (%+v)", ride.Available, ride)
	}
	if ride.NextStopID != env.stop2ID || ride.NextStop != "Stop2" {
		t.Fatalf("next stop after update: %+v", ride)
	}
	if ride.Latitude != 6.35 || ride.Longitude != 3.35 {
		t.Fatalf("ride coordinates after update: %+v", ride)
	}

	// A next stop that is not on the ride's route is rejected.
	w = env.do(t, http.MethodPut, "/api/admin/update-ride", env.adminToken, map[string]any{
		"rideid": rideID, "capacity": 5, "longitude": 3.35, "latitude": 6.35,
		"nextstopid": "00000000-0000-0000-0000-000000000000",
	})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("update ride with foreign next stop: got %d, body %s", w.Code, w.Body.String())
	}
}

func TestFindRideByRoute(t *testing.T) {
	env := setupEnv(t)
	rideID := createRide(t, env)

	w := env.do(t, http.MethodGet, fmt.Sprintf("/api/user/find-ride-route?route_id=%s", env.routeID), env.userToken, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("find by route: got %d, body %s", w.Code, w.Body.String())
	}
	rides := decode[ridesResponse](t, w)
	if len(rides.Rides) != 1 || rides.Rides[0].RideID != rideID || rides.Rides[0].Available != 40 {
		t.Fatalf("find by route results: %+v", rides.Rides)
	}
}

func TestFindRidesByStops(t *testing.T) {
	env := setupEnv(t)
	rideID := createRide(t, env)

	// Stop1 -> Stop3 follows the route order: ride found.
	w := env.do(t, http.MethodGet, fmt.Sprintf("/api/user/find-ride-stop?start_id=%s&stop_id=%s", env.stop1ID, env.stop3ID), env.userToken, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("find by stops: got %d, body %s", w.Code, w.Body.String())
	}
	rides := decode[ridesResponse](t, w)
	if len(rides.Rides) != 1 || rides.Rides[0].RideID != rideID {
		t.Fatalf("find Stop1->Stop3: %+v", rides.Rides)
	}

	// Reverse direction does not follow this route: nothing found.
	w = env.do(t, http.MethodGet, fmt.Sprintf("/api/user/find-ride-stop?start_id=%s&stop_id=%s", env.stop3ID, env.stop1ID), env.userToken, nil)
	rides = decode[ridesResponse](t, w)
	if len(rides.Rides) != 0 {
		t.Fatalf("find Stop3->Stop1 should be empty: %+v", rides.Rides)
	}
}

func TestListBusesCatalog(t *testing.T) {
	env := setupEnv(t)

	w := env.do(t, http.MethodGet, "/api/user/catalog/buses", env.userToken, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("catalog buses: got %d, body %s", w.Code, w.Body.String())
	}
	buses := decode[struct {
		Buses []struct {
			ID       string `json:"id"`
			Capacity int    `json:"capacity"`
			License  string `json:"license"`
		} `json:"buses"`
	}](t, w)
	if len(buses.Buses) != 1 || buses.Buses[0].ID != env.busID || buses.Buses[0].License != "ABC-123" {
		t.Fatalf("catalog buses: %+v", buses.Buses)
	}
}

func TestListRidesCatalog(t *testing.T) {
	env := setupEnv(t)
	rideID := createRide(t, env)

	w := env.do(t, http.MethodGet, "/api/user/catalog/rides", env.userToken, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("catalog rides: got %d, body %s", w.Code, w.Body.String())
	}
	rides := decode[ridesResponse](t, w)
	if len(rides.Rides) != 1 || rides.Rides[0].RideID != rideID {
		t.Fatalf("catalog rides: %+v", rides.Rides)
	}
}

func TestRideNotificationFlow(t *testing.T) {
	env := setupEnv(t)
	rideID := createRide(t, env)

	// Alert when the ride is 1 stop away from Stop3.
	w := env.do(t, http.MethodPost, "/api/user/notify", env.userToken, map[string]any{
		"rideid": rideID, "stopid": env.stop3ID, "notify": 1,
	})
	if w.Code != http.StatusOK {
		t.Fatalf("set notification: got %d, body %s", w.Code, w.Body.String())
	}

	update := func(nextStop string) {
		t.Helper()
		w := env.do(t, http.MethodPut, "/api/admin/update-ride", env.adminToken, map[string]any{
			"rideid": rideID, "capacity": 0, "longitude": 3.2, "latitude": 6.2, "nextstopid": nextStop,
		})
		if w.Code != http.StatusAccepted {
			t.Fatalf("update ride: got %d, body %s", w.Code, w.Body.String())
		}
	}
	inboxCount := func() []schemas.ViewInbox {
		t.Helper()
		w := env.do(t, http.MethodGet, "/api/user/inbox", env.userToken, nil)
		return decode[struct {
			Inbox []schemas.ViewInbox `json:"inbox"`
		}](t, w).Inbox
	}

	// Ride at Stop1 is 2 stops away from Stop3: no alert yet.
	update(env.stop1ID)
	if got := inboxCount(); len(got) != 0 {
		t.Fatalf("alert fired too early: %+v", got)
	}

	// Ride at Stop2 is 1 stop away: alert fires exactly once.
	update(env.stop2ID)
	got := inboxCount()
	if len(got) != 1 || !strings.Contains(got[0].Msg, "1 stop(s) away from Stop3") {
		t.Fatalf("expected one distance alert, got %+v", got)
	}

	// Further updates must not duplicate the alert.
	update(env.stop3ID)
	update(env.stop2ID)
	if got := inboxCount(); len(got) != 1 {
		t.Fatalf("alert duplicated: %+v inbox", got)
	}

	// Cancelling works, and cancelling again is a 404.
	w = env.do(t, http.MethodDelete, "/api/user/notify", env.userToken, map[string]any{
		"rideid": rideID, "stopid": env.stop3ID,
	})
	if w.Code != http.StatusOK {
		t.Fatalf("cancel notification: got %d, body %s", w.Code, w.Body.String())
	}
	w = env.do(t, http.MethodDelete, "/api/user/notify", env.userToken, map[string]any{
		"rideid": rideID, "stopid": env.stop3ID,
	})
	if w.Code != http.StatusNotFound {
		t.Fatalf("cancel missing notification: got %d, body %s", w.Code, w.Body.String())
	}
}
