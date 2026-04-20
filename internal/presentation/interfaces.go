// Package presentation defines the presentation layer interfaces.
// Currently contains only interface definitions with no implementation logic.
package presentation

import "booking-platform/internal/models"

// HotelChainPresenter defines how hotel chain data is presented.
type HotelChainPresenter interface {
	PresentAll(chains []models.HotelChain) error
	PresentOne(chain *models.HotelChain) error
}

// HotelPresenter defines how hotel data is presented.
type HotelPresenter interface {
	PresentAll(hotels []models.Hotel) error
	PresentOne(hotel *models.Hotel) error
}

// RoomPresenter defines how room data is presented.
type RoomPresenter interface {
	PresentAvailable(rooms []models.Room, checkIn, checkOut string) error
	PresentDetails(room *models.Room) error
}

// ReservationPresenter defines how reservation data is presented.
type ReservationPresenter interface {
	PresentConfirmation(reservation *models.Reservation) error
	PresentAll(reservations []models.Reservation) error
}

// ReviewPresenter defines how review data is presented.
type ReviewPresenter interface {
	PresentHotelReviews(reviews []models.Review) error
	PresentOne(review *models.Review) error
}

// ImportPresenter defines how import progress is presented.
type ImportPresenter interface {
	PresentProgress(current, total int) error
	PresentComplete(total int) error
	PresentError(err error) error
}
