package dal

import "booking-mvc/internal/models"

type HotelChainRepository interface {
	FindAll() ([]models.HotelChain, error)
	Count() (int64, error)
	Create(chain *models.HotelChain) error
}

type HotelRepository interface {
	FindAll() ([]models.Hotel, error)
	FindByID(id uint) (*models.Hotel, error)
}

type RoomRepository interface {
	FindAll() ([]models.Room, error)
	FindByID(id uint) (*models.Room, error)
	FindByHotelID(hotelID uint) ([]models.Room, error)
	Create(room *models.Room) error
}

type ReviewRepository interface {
	FindByHotelID(hotelID uint) ([]models.Review, error)
	Create(review *models.Review) error
}

type ReservationRepository interface {
	FindAll() ([]models.Reservation, error)
	FindByID(id uint) (*models.Reservation, error)
	Create(reservation *models.Reservation) error
	Update(reservation *models.Reservation) error
	Delete(id uint) error
}
