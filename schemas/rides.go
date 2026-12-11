package schemas

type CreateRide struct {
	BusID   string `json:"busid" binding:"required"`
	RouteID string `json:"routeid" binding:"required"`
}

type UpdateRide struct {
	RideID    string  `json:"rideid" binding:"required"`
	Capacity  int     `json:"capacity" binding:"omitempty,min=0"`
	Longitude float64 `json:"longitude" binding:"required"`
	Latitude  float64 `json:"latitude" binding:"required"`
	// NextStopID is optional; when set it must be a stop on the ride's route.
	NextStopID string `json:"nextstopid" binding:"omitempty"`
}

type GetRide struct {
	RideID string `json:"rideid" binding:"required"`
}

type FindRideByRoute struct {
	RouteID string `json:"routeid" binding:"required"`
}

type FindRideByStops struct {
	Start string `json:"start" binding:"required"`
	Stop  string `json:"stop" binding:"required"`
}

// FindRidesRespsonse is the summary of a ride returned by search/list endpoints.
type FindRidesRespsonse struct {
	RideID      string  `json:"ride_id"`
	RouteID     string  `json:"route_id"`
	RouteName   string  `json:"route_name"`
	NextStopID  string  `json:"next_stop_id"`
	NextStop    string  `json:"next_stop"`
	Available   int     `json:"available"`
	BusCapacity int     `json:"bus_capacity"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
}

type ViewRide struct {
	RideID      string  `json:"ride_id"`
	RouteID     string  `json:"route_id"`
	RouteName   string  `json:"route_name"`
	NextStopID  string  `json:"next_stop_id"`
	NextStop    string  `json:"next_stop"`
	Available   int     `json:"available"`
	BusCapacity int     `json:"bus_capacity"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
}
