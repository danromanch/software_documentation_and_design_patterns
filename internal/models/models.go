package models

import (
	"time"

	"gorm.io/gorm"
)

type HotelChain struct {
	gorm.Model
	Name    string `gorm:"not null"`
	Country string
	APIKey  string
	Hotels  []Hotel `gorm:"foreignKey:HotelChainID"`
}

type Hotel struct {
	gorm.Model
	StarRating   int    `gorm:"not null"`
	City         string `gorm:"not null"`
	Address      string `gorm:"not null"`
	Name         string `gorm:"not null"`
	Status       string `gorm:"not null;default:'active'"`
	HotelChainID uint   `gorm:"not null;index"`
	HotelChain   HotelChain
	Rooms        []Room        `gorm:"foreignKey:HotelID"`
	Reviews      []Review      `gorm:"foreignKey:HotelID"`
	Reservations []Reservation `gorm:"foreignKey:HotelID"`
}

type Room struct {
	gorm.Model
	Type          string  `gorm:"not null"`
	Floor         int     `gorm:"not null"`
	PricePerNight float64 `gorm:"not null"`
	HotelID       uint    `gorm:"not null;index"`
	Hotel         Hotel
	Reservations  []Reservation `gorm:"foreignKey:RoomID"`
}

type Review struct {
	gorm.Model
	Rating  float64 `gorm:"not null"`
	Setup   float64
	HotelID uint `gorm:"not null;index"`
	Hotel   Hotel
}

type Reservation struct {
	gorm.Model
	CheckIn    time.Time `gorm:"not null"`
	CheckOut   time.Time `gorm:"not null"`
	TotalPrice float64   `gorm:"not null"`
	GuestCount int       `gorm:"not null;default:1"`
	CreatedBy  string    `gorm:"not null"`
	HotelID    uint      `gorm:"not null;index"`
	Hotel      Hotel
	RoomID     uint `gorm:"not null;index"`
	Room       Room
}
