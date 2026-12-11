package unit

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"BMS/schemas"
)

func TestCreateStop(t *testing.T) {
	env := setupEnv(t)
	w := env.do(t, http.MethodPost, "/api/admin/create-stop", env.adminToken, map[string]any{
		"name": "New Stop", "long": 3.4, "lat": 6.4,
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("create stop: got %d, body %s", w.Code, w.Body.String())
	}

	// Regular users cannot create stops.
	w = env.do(t, http.MethodPost, "/api/admin/create-stop", env.userToken, map[string]any{
		"name": "Nope", "long": 3.4, "lat": 6.4,
	})
	if w.Code != http.StatusForbidden {
		t.Fatalf("create stop as user: got %d, body %s", w.Code, w.Body.String())
	}
}

func TestCreateRouteAndCatalog(t *testing.T) {
	env := setupEnv(t)

	// Seeded route is discoverable via the catalogue, stops in order.
	w := env.do(t, http.MethodGet, "/api/user/catalog/routes", env.userToken, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("catalog routes: got %d, body %s", w.Code, w.Body.String())
	}
	routes := decode[struct {
		Routes []schemas.ViewRoute `json:"routes"`
	}](t, w)
	if len(routes.Routes) != 1 || routes.Routes[0].RouteID != env.routeID {
		t.Fatalf("catalog routes: %+v", routes.Routes)
	}
	if len(routes.Routes[0].Stops) != 3 || routes.Routes[0].Stops[0].StopID != env.stop1ID || routes.Routes[0].Stops[2].StopID != env.stop3ID {
		t.Fatalf("catalog route stops out of order: %+v", routes.Routes[0].Stops)
	}

	w = env.do(t, http.MethodGet, "/api/user/catalog/stops", env.userToken, nil)
	stops := decode[struct {
		Stops []schemas.ViewStop `json:"stops"`
	}](t, w)
	if w.Code != http.StatusOK || len(stops.Stops) != 3 {
		t.Fatalf("catalog stops: code=%d %+v", w.Code, stops.Stops)
	}

	w = env.do(t, http.MethodGet, fmt.Sprintf("/api/user/catalog/route?route_id=%s", env.routeID), env.userToken, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("catalog route detail: got %d, body %s", w.Code, w.Body.String())
	}
	detail := decode[struct {
		Route schemas.ViewRoute `json:"route"`
	}](t, w)
	if detail.Route.Name != "Route1" || len(detail.Route.Stops) != 3 {
		t.Fatalf("route detail: %+v", detail.Route)
	}
}

func TestCreateRoute(t *testing.T) {
	env := setupEnv(t)
	w := env.do(t, http.MethodPost, "/api/admin/create-route", env.adminToken, map[string]any{
		"name":  "Route2",
		"stops": []string{env.stop3ID, env.stop1ID},
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("create route: got %d, body %s", w.Code, w.Body.String())
	}
	id := decode[struct {
		ID string `json:"id"`
	}](t, w).ID
	if id == "" {
		t.Fatalf("create route: no id returned")
	}

	// Unknown stop id is rejected.
	w = env.do(t, http.MethodPost, "/api/admin/create-route", env.adminToken, map[string]any{
		"name":  "RouteBad",
		"stops": []string{"00000000-0000-0000-0000-000000000000"},
	})
	if w.Code == http.StatusCreated {
		t.Fatalf("create route with bad stop should fail, body %s", w.Body.String())
	}
}

func TestEditStopNotifiesSavers(t *testing.T) {
	env := setupEnv(t)

	w := env.do(t, http.MethodPut, "/api/user/save-stop", env.userToken, map[string]any{"stopid": env.stop1ID})
	if w.Code != http.StatusOK {
		t.Fatalf("save stop: got %d, body %s", w.Code, w.Body.String())
	}

	w = env.do(t, http.MethodPut, "/api/admin/update-stop", env.adminToken, map[string]any{
		"stopid": env.stop1ID, "name": "Stop One Renamed", "long": 3.11, "lat": 6.11,
	})
	if w.Code != http.StatusAccepted {
		t.Fatalf("edit stop: got %d, body %s", w.Code, w.Body.String())
	}

	w = env.do(t, http.MethodGet, "/api/user/inbox", env.userToken, nil)
	inbox := decode[struct {
		Inbox []schemas.ViewInbox `json:"inbox"`
	}](t, w)
	found := false
	for _, m := range inbox.Inbox {
		if strings.Contains(m.Msg, "Stop One Renamed") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected inbox notification about edited stop, got %+v", inbox.Inbox)
	}
}

func TestEditRoute(t *testing.T) {
	env := setupEnv(t)

	w := env.do(t, http.MethodPut, "/api/admin/update-route", env.adminToken, map[string]any{
		"routeid": env.routeID,
		"name":    "Route1 Renamed",
		"stops":   []string{env.stop2ID, env.stop3ID},
	})
	if w.Code != http.StatusAccepted {
		t.Fatalf("edit route: got %d, body %s", w.Code, w.Body.String())
	}

	w = env.do(t, http.MethodGet, fmt.Sprintf("/api/user/catalog/route?route_id=%s", env.routeID), env.userToken, nil)
	detail := decode[struct {
		Route schemas.ViewRoute `json:"route"`
	}](t, w)
	if detail.Route.Name != "Route1 Renamed" {
		t.Fatalf("route name not updated: %+v", detail.Route)
	}
	if len(detail.Route.Stops) != 2 || detail.Route.Stops[0].StopID != env.stop2ID {
		t.Fatalf("route stops not updated: %+v", detail.Route.Stops)
	}
}

func TestDeleteStopAndRoute(t *testing.T) {
	env := setupEnv(t)

	w := env.do(t, http.MethodPost, "/api/admin/create-stop", env.adminToken, map[string]any{
		"name": "Temp Stop", "long": 3.9, "lat": 6.9,
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("create temp stop: got %d, body %s", w.Code, w.Body.String())
	}
	stop := decode[struct {
		Stop struct {
			ID string `json:"ID"`
		} `json:"stop"`
	}](t, w)
	if stop.Stop.ID == "" {
		t.Fatalf("created stop has no ID: %s", w.Body.String())
	}

	w = env.do(t, http.MethodDelete, "/api/admin/del-stop", env.adminToken, map[string]any{"stopid": stop.Stop.ID})
	if w.Code != http.StatusOK {
		t.Fatalf("delete stop: got %d, body %s", w.Code, w.Body.String())
	}
	w = env.do(t, http.MethodDelete, "/api/admin/del-stop", env.adminToken, map[string]any{"stopid": stop.Stop.ID})
	if w.Code != http.StatusNotFound {
		t.Fatalf("delete missing stop: got %d, body %s", w.Code, w.Body.String())
	}

	w = env.do(t, http.MethodPost, "/api/admin/create-route", env.adminToken, map[string]any{
		"name":  "Temp Route",
		"stops": []string{env.stop1ID},
	})
	routeID := decode[struct {
		ID string `json:"id"`
	}](t, w).ID

	w = env.do(t, http.MethodDelete, "/api/admin/del-route", env.adminToken, map[string]any{"routeid": routeID})
	if w.Code != http.StatusOK {
		t.Fatalf("delete route: got %d, body %s", w.Code, w.Body.String())
	}
	w = env.do(t, http.MethodDelete, "/api/admin/del-route", env.adminToken, map[string]any{"routeid": routeID})
	if w.Code != http.StatusNotFound {
		t.Fatalf("delete missing route: got %d, body %s", w.Code, w.Body.String())
	}
}
