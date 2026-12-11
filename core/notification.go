package core

import (
	"fmt"

	"BMS/model"
)

type Notification interface {
	NotifyStopChange(uids []string, sid string)
	NotifyRouteChange(uids []string, rid string)
	NotifyRide(rid, sid, uid string, stops int) error
	CheckRide(rid string)
}

type Notify struct {
	DB DB
}

func (n Notify) NotifyStopChange(uids []string, sid string) {
	if len(uids) == 0 {
		return
	}
	var stop model.Stop
	if err := n.DB.FetchStop(sid, &stop); err != nil {
		return
	}
	_ = n.DB.SendMessages(uids, fmt.Sprintf("Stop %q has been updated.", stop.Name))
}

func (n Notify) NotifyRouteChange(uids []string, rid string) {
	if len(uids) == 0 {
		return
	}
	var route model.Route
	if err := n.DB.FetchRoute(rid, &route); err != nil {
		return
	}
	_ = n.DB.SendMessages(uids, fmt.Sprintf("Route %q has been updated.", route.Name))
}

// NotifyRide subscribes uid to an alert when ride rid is within `stops`
// stops of stop sid.
func (n Notify) NotifyRide(rid, sid, uid string, stops int) error {
	if err := n.DB.VerifyRideNotify(rid); err != nil {
		return err
	}
	var stop model.Stop
	if err := n.DB.FetchStop(sid, &stop); err != nil {
		return err
	}
	return n.DB.AddRideNotification(&model.RideNotification{
		UserID: uid,
		RideID: rid,
		StopID: sid,
		Notify: stops,
	})
}

// CheckRide alerts every subscriber whose target stop is now within their
// configured distance, based on the ride's current next stop position on
// its route. Each subscription fires at most once.
func (n Notify) CheckRide(rid string) {
	var ride model.Ride
	if err := n.DB.GetRide(rid, &ride); err != nil {
		return
	}

	var subs []model.RideNotification
	if err := n.DB.GetRideNotifications(rid, &subs); err != nil || len(subs) == 0 {
		return
	}

	var route model.Route
	if err := n.DB.FetchRoute(ride.RouteID, &route); err != nil {
		return
	}

	position := make(map[string]int, len(route.Stops))
	name := make(map[string]string, len(route.Stops))
	for _, link := range route.Stops {
		position[link.StopID] = link.Position
		name[link.StopID] = link.Stop.Name
	}

	nextPos, ok := position[ride.NextStopID]
	if !ok {
		return
	}

	for _, sub := range subs {
		targetPos, ok := position[sub.StopID]
		if !ok {
			continue
		}
		away := targetPos - nextPos
		if away < 0 || away > sub.Notify {
			continue
		}

		var msg string
		if away == 0 {
			msg = fmt.Sprintf("Your bus on route %s is now at %s.", route.Name, name[sub.StopID])
		} else {
			msg = fmt.Sprintf("Your bus on route %s is %d stop(s) away from %s.", route.Name, away, name[sub.StopID])
		}
		if err := n.DB.SendMessages([]string{sub.UserID}, msg); err != nil {
			continue
		}
		_ = n.DB.MarkRideNotificationNotified(sub.ID)
	}
}
