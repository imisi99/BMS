package core

type Notification interface {
	NotifyStopChange(uid, sid string)
	NotifyRouteChange(uid, rid string)
}
