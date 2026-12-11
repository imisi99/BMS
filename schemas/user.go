// Package schemas
package schemas

type AddUser struct {
	FullName string `json:"fullname" binding:"required"`
	UserName string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type VerifyUser struct {
	UserName string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type ViewSavedRoutes struct {
	RouteID string `json:"route_id"`
	Name    string `json:"name"`
	Start   string `json:"start"`
	Stop    string `json:"stop"`
}

type ViewSavedStops struct {
	StopID string `json:"stop_id"`
	Name   string `json:"name"`
}

type ViewInbox struct {
	MsgID string `json:"msg_id"`
	Msg   string `json:"msg"`
	Rec   string `json:"received_at"`
}

type DeleteMsg struct {
	MsgID string `json:"msgid" binding:"required"`
}

type SetNotificationRide struct {
	RideID string `json:"rideid" binding:"required"`
	StopID string `json:"stopid" binding:"required"`
	Notify int    `json:"notify" binding:"omitempty,min=0"`
}

type CancelRideNotify struct {
	RideID string `json:"rideid" binding:"required"`
	StopID string `json:"stopid" binding:"required"`
}
