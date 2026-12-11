package model

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Ride struct {
	GormModel

	BusID      string `gorm:"column:busid;not null"`
	RouteID    string `gorm:"column:routeid;not null"`
	NextStopID string `gorm:"column:stopid; not null"`
	Longitude  float64
	Latitude   float64
	Capacity   int

	NextStop *Stop  `gorm:"foreignKey:NextStopID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Bus      *Bus   `gorm:"foreignKey:BusID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Route    *Route `gorm:"foreignKey:RouteID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

func (r *Ride) BeforeCreate(tx *gorm.DB) (err error) {
	if r.ID == "" {
		r.ID = uuid.NewString()
	}
	return err
}

// RideNotification is a user's subscription to be alerted when a ride is
// within Notify stops of StopID on the ride's route.
type RideNotification struct {
	GormModel

	UserID   string `gorm:"not null;index"`
	RideID   string `gorm:"not null;index"`
	StopID   string `gorm:"not null"`
	Notify   int    `gorm:"not null"` // stops before the target stop to alert
	Notified bool   `gorm:"not null;default:false"`

	User *User `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Ride *Ride `gorm:"foreignKey:RideID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Stop *Stop `gorm:"foreignKey:StopID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

func (n *RideNotification) BeforeCreate(tx *gorm.DB) (err error) {
	if n.ID == "" {
		n.ID = uuid.NewString()
	}
	return err
}
