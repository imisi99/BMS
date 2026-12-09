// Package model
package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	GormModel

	FullName string `gorm:"column:fullname;not null"`
	UserName string `gorm:"column:username;not null;index"`
	Email    string `gorm:"unique;not null"`
	Password string `gorm:"not null"`
	Admin    bool   `gorm:"not null"`

	// Relatons
	Routes []*Route    `gorm:"many2many:user_routes"`
	Stops  []*Stop     `gorm:"many2many:user_stops"`
	Inbox  []*Messages `gorm:"foreignKey:UserID"`
}

type Messages struct {
	GormModel
	UserID string `gorm:"column:userid"`
	Msg    string `gorm:"not null"`
	User   *User  `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

type UserStop struct {
	UserID string `gorm:"primaryKey"`
	StopID string `gorm:"primaryKey"`

	// Relations:
	User *User `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Stop *Stop `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

type UserRoute struct {
	UserID  string `gorm:"primaryKey"`
	RouteID string `gorm:"primaryKey"`

	// Relations
	User  *User  `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Route *Route `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

func (m *Messages) BeforeCreate(tx *gorm.DB) (err error) {
	if m.ID == "" {
		m.ID = uuid.NewString()
	}
	return err
}

func (u *User) BeforeCreate(tx *gorm.DB) (err error) {
	if u.ID == "" {
		u.ID = uuid.NewString()
	}
	return err
}

type GormModel struct {
	ID        string `gorm:"type:char(36);primaryKey"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}
