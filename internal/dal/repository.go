package dal

import (
	"booking-platform/internal/models"

	"gorm.io/gorm"
)

// --- HotelChain ---

type hotelChainRepo struct{ db *gorm.DB }

func NewHotelChainRepository(db *gorm.DB) HotelChainRepository { return &hotelChainRepo{db: db} }

func (r *hotelChainRepo) Create(chain *models.HotelChain) error {
	return r.db.Create(chain).Error
}

func (r *hotelChainRepo) FindByName(name string) (*models.HotelChain, error) {
	var chain models.HotelChain
	err := r.db.Where("name = ?", name).First(&chain).Error
	if err != nil {
		return nil, err
	}
	return &chain, nil
}

func (r *hotelChainRepo) FindAll() ([]models.HotelChain, error) {
	var chains []models.HotelChain
	err := r.db.Find(&chains).Error
	return chains, err
}

// --- Hotel ---

type hotelRepo struct{ db *gorm.DB }

func NewHotelRepository(db *gorm.DB) HotelRepository { return &hotelRepo{db: db} }

func (r *hotelRepo) Create(hotel *models.Hotel) error {
	return r.db.Create(hotel).Error
}

func (r *hotelRepo) FindByNameAndChain(name string, chainID uint) (*models.Hotel, error) {
	var hotel models.Hotel
	err := r.db.Where("name = ? AND hotel_chain_id = ?", name, chainID).First(&hotel).Error
	if err != nil {
		return nil, err
	}
	return &hotel, nil
}

func (r *hotelRepo) FindAll() ([]models.Hotel, error) {
	var hotels []models.Hotel
	err := r.db.Preload("HotelChain").Find(&hotels).Error
	return hotels, err
}

// --- Room ---

type roomRepo struct{ db *gorm.DB }

func NewRoomRepository(db *gorm.DB) RoomRepository { return &roomRepo{db: db} }

func (r *roomRepo) Create(room *models.Room) error {
	return r.db.Create(room).Error
}

func (r *roomRepo) FindByHotelAndType(hotelID uint, roomType string, floor int) (*models.Room, error) {
	var room models.Room
	err := r.db.Where("hotel_id = ? AND type = ? AND floor = ?", hotelID, roomType, floor).First(&room).Error
	if err != nil {
		return nil, err
	}
	return &room, nil
}

// --- Review ---

type reviewRepo struct{ db *gorm.DB }

func NewReviewRepository(db *gorm.DB) ReviewRepository { return &reviewRepo{db: db} }

func (r *reviewRepo) Create(review *models.Review) error {
	return r.db.Create(review).Error
}

func (r *reviewRepo) FindByHotelID(hotelID uint) ([]models.Review, error) {
	var reviews []models.Review
	err := r.db.Where("hotel_id = ?", hotelID).Find(&reviews).Error
	return reviews, err
}

// --- Reservation ---

type reservationRepo struct{ db *gorm.DB }

func NewReservationRepository(db *gorm.DB) ReservationRepository {
	return &reservationRepo{db: db}
}

func (r *reservationRepo) Create(reservation *models.Reservation) error {
	return r.db.Create(reservation).Error
}

func (r *reservationRepo) FindByCreatedBy(createdBy string) ([]models.Reservation, error) {
	var reservations []models.Reservation
	err := r.db.Where("created_by = ?", createdBy).Find(&reservations).Error
	return reservations, err
}
