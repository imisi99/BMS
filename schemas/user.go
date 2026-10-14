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
	RouteID string
	Name    string
	Start   string
	Stop    string
}

type ViewSavedStops struct {
	StopID string
	Name   string
}

type ViewInbox struct {
	MsgID string
	Msg   string
	Rec   string
}

type DeleteMsg struct {
	MsgID string `json:"msgid" binding:"required"`
}

type SetNotificationRide struct {
	RideID string `json:"rideid" binding:"required"`
	StopID string `json:"stopid" binding:"required"`
	Notify int    `json:"notify" binding:"required"`
}
