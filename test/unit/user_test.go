package unit

import (
	"net/http"
	"strings"
	"testing"

	"BMS/model"
	"BMS/schemas"
)

func TestAddUser(t *testing.T) {
	env := setupEnv(t)
	w := env.do(t, http.MethodPost, "/signup", "", map[string]any{
		"fullname": "John David",
		"username": "Johnny23",
		"email":    "johndavid@gmail.com",
		"password": "JohnDavid1",
	})
	if w.Code != http.StatusOK {
		t.Fatalf("signup: got %d, body %s", w.Code, w.Body.String())
	}
	tok := decode[Token](t, w)
	if tok.Token == "" {
		t.Fatalf("signup: empty token in %s", w.Body.String())
	}
}

func TestVerifyUser(t *testing.T) {
	env := setupEnv(t)

	w := env.do(t, http.MethodPost, "/login", "", map[string]any{
		"username": "rider1",
		"password": "Password1",
	})
	if w.Code != http.StatusOK {
		t.Fatalf("login: got %d, body %s", w.Code, w.Body.String())
	}
	if decode[Token](t, w).Token == "" {
		t.Fatalf("login: empty token")
	}

	// Email also works as the username field.
	w = env.do(t, http.MethodPost, "/login", "", map[string]any{
		"username": "rider@example.com",
		"password": "Password1",
	})
	if w.Code != http.StatusOK {
		t.Fatalf("login by email: got %d, body %s", w.Code, w.Body.String())
	}
}

func TestVerifyUserFail(t *testing.T) {
	env := setupEnv(t)
	w := env.do(t, http.MethodPost, "/login", "", map[string]any{
		"username": "rider1",
		"password": "wrong-password",
	})
	if w.Code != http.StatusNotFound {
		t.Fatalf("bad login: got %d, body %s", w.Code, w.Body.String())
	}
}

func TestSaveGetRemoveRouteAndStop(t *testing.T) {
	env := setupEnv(t)

	w := env.do(t, http.MethodPut, "/api/user/save-route", env.userToken, map[string]any{"routeid": env.routeID})
	if w.Code != http.StatusOK {
		t.Fatalf("save route: got %d, body %s", w.Code, w.Body.String())
	}
	w = env.do(t, http.MethodPut, "/api/user/save-stop", env.userToken, map[string]any{"stopid": env.stop1ID})
	if w.Code != http.StatusOK {
		t.Fatalf("save stop: got %d, body %s", w.Code, w.Body.String())
	}

	w = env.do(t, http.MethodGet, "/api/user/routes", env.userToken, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("get routes: got %d, body %s", w.Code, w.Body.String())
	}
	routes := decode[struct {
		Routes []schemas.ViewSavedRoutes `json:"routes"`
	}](t, w)
	if len(routes.Routes) != 1 || routes.Routes[0].RouteID != env.routeID {
		t.Fatalf("saved routes: %+v", routes.Routes)
	}
	if routes.Routes[0].Start != "Stop1" || routes.Routes[0].Stop != "Stop3" {
		t.Fatalf("saved route endpoints: %+v", routes.Routes[0])
	}

	w = env.do(t, http.MethodGet, "/api/user/stops", env.userToken, nil)
	stops := decode[struct {
		Stops []schemas.ViewSavedStops `json:"stops"`
	}](t, w)
	if w.Code != http.StatusOK || len(stops.Stops) != 1 || stops.Stops[0].StopID != env.stop1ID {
		t.Fatalf("saved stops: code=%d %+v", w.Code, stops.Stops)
	}

	// Removing the saved items empties the lists again.
	w = env.do(t, http.MethodDelete, "/api/user/rem-route", env.userToken, map[string]any{"routeid": env.routeID})
	if w.Code != http.StatusOK {
		t.Fatalf("remove route: got %d, body %s", w.Code, w.Body.String())
	}
	w = env.do(t, http.MethodDelete, "/api/user/rem-stop", env.userToken, map[string]any{"stopid": env.stop1ID})
	if w.Code != http.StatusOK {
		t.Fatalf("remove stop: got %d, body %s", w.Code, w.Body.String())
	}

	w = env.do(t, http.MethodGet, "/api/user/routes", env.userToken, nil)
	routes = decode[struct {
		Routes []schemas.ViewSavedRoutes `json:"routes"`
	}](t, w)
	if len(routes.Routes) != 0 {
		t.Fatalf("routes after remove: %+v", routes.Routes)
	}
	w = env.do(t, http.MethodGet, "/api/user/stops", env.userToken, nil)
	stops = decode[struct {
		Stops []schemas.ViewSavedStops `json:"stops"`
	}](t, w)
	if len(stops.Stops) != 0 {
		t.Fatalf("stops after remove: %+v", stops.Stops)
	}
}

func TestFetchInboxAndDeleteMsg(t *testing.T) {
	env := setupEnv(t)

	msg := &model.Messages{UserID: env.userID, Msg: "Bus delayed by 10 minutes"}
	if err := env.db.DB.Create(msg).Error; err != nil {
		t.Fatal(err)
	}

	w := env.do(t, http.MethodGet, "/api/user/inbox", env.userToken, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("inbox: got %d, body %s", w.Code, w.Body.String())
	}
	inbox := decode[struct {
		Inbox []schemas.ViewInbox `json:"inbox"`
	}](t, w)
	if len(inbox.Inbox) != 1 || inbox.Inbox[0].MsgID != msg.ID || !strings.Contains(inbox.Inbox[0].Msg, "delayed") {
		t.Fatalf("inbox contents: %+v", inbox.Inbox)
	}
	if inbox.Inbox[0].Rec == "" {
		t.Fatalf("inbox received_at should not be empty")
	}

	w = env.do(t, http.MethodDelete, "/api/user/del-msg", env.userToken, map[string]any{"msgid": msg.ID})
	if w.Code != http.StatusOK {
		t.Fatalf("delete msg: got %d, body %s", w.Code, w.Body.String())
	}

	w = env.do(t, http.MethodGet, "/api/user/inbox", env.userToken, nil)
	inbox = decode[struct {
		Inbox []schemas.ViewInbox `json:"inbox"`
	}](t, w)
	if len(inbox.Inbox) != 0 {
		t.Fatalf("inbox after delete: %+v", inbox.Inbox)
	}
}
