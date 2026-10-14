package core

type Notification interface {
	NotifyStopChange(uids []string, sid string)
	NotifyRouteChange(uids []string, rid string)
	NotifyRide(rid, sid, uid string, stops int)
	CheckRide(rid string)
}

type Notify struct {
	DB DB
}

func (n Notify) CheckRide(rid string) {
}
