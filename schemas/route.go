package schemas

type CreateRoute struct {
	Name  string   `json:"name" binding:"required"`
	Stops []string `json:"stops" binding:"required"`
}

type CreateStop struct {
	Name      string  `json:"name" binding:"required"`
	Longitude float64 `json:"long" binding:"required"`
	Latitude  float64 `json:"lat" binding:"required"`
}

type UpdateRoute struct {
	RouteID string `json:"routeid" binding:"required"`
}

type UpdateStop struct {
	StopID string `json:"stopid" binding:"required"`
}
type EditStop struct {
	CreateStop
	UpdateStop
}
type EditRoute struct {
	UpdateRoute
	CreateRoute
}

type ViewStop struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type ViewRouteStop struct {
	StopID    string  `json:"stop_id"`
	Name      string  `json:"name"`
	Position  int     `json:"position"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type ViewRoute struct {
	RouteID string          `json:"route_id"`
	Name    string          `json:"name"`
	Stops   []ViewRouteStop `json:"stops"`
}
