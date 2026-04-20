package dal

import "booking-platform/internal/models"

// CSVReader defines the interface for reading data from a CSV file.
type CSVReader interface {
	ReadAll(filePath string) ([]models.CSVRecord, error)
}

// HotelChainRepository defines CRUD operations for hotel chains.
type HotelChainRepository interface {
	Create(chain *models.HotelChain) error
	FindByName(name string) (*models.HotelChain, error)
	FindAll() ([]models.HotelChain, error)
}

// HotelRepository defines CRUD operations for hotels.
type HotelRepository interface {
	Create(hotel *models.Hotel) error
	FindByNameAndChain(name string, chainID uint) (*models.Hotel, error)
	FindAll() ([]models.Hotel, error)
}

// RoomRepository defines CRUD operations for rooms.
type RoomRepository interface {
	Create(room *models.Room) error
	FindByHotelAndType(hotelID uint, roomType string, floor int) (*models.Room, error)
}

// ReviewRepository defines CRUD operations for reviews.
type ReviewRepository interface {
	Create(review *models.Review) error
	FindByHotelID(hotelID uint) ([]models.Review, error)
}

// ReservationRepository defines CRUD operations for reservations.
type ReservationRepository interface {
	Create(reservation *models.Reservation) error
	FindByCreatedBy(createdBy string) ([]models.Reservation, error)
}
