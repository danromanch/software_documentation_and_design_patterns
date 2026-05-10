package dal

import (
	"booking-mvc/internal/models"

	"gorm.io/gorm"
)

// --- HotelChain ---

type hotelChainRepo struct{ db *gorm.DB }

func NewHotelChainRepository(db *gorm.DB) HotelChainRepository { return &hotelChainRepo{db: db} }

func (r *hotelChainRepo) FindAll() ([]models.HotelChain, error) {
	var chains []models.HotelChain
	return chains, r.db.Find(&chains).Error
}

func (r *hotelChainRepo) Count() (int64, error) {
	var count int64
	return count, r.db.Model(&models.HotelChain{}).Count(&count).Error
}

func (r *hotelChainRepo) Create(chain *models.HotelChain) error {
	return r.db.Create(chain).Error
}

// --- Hotel ---

type hotelRepo struct{ db *gorm.DB }

func NewHotelRepository(db *gorm.DB) HotelRepository { return &hotelRepo{db: db} }

func (r *hotelRepo) FindAll() ([]models.Hotel, error) {
	var hotels []models.Hotel
	return hotels, r.db.Preload("HotelChain").Find(&hotels).Error
}

func (r *hotelRepo) FindByID(id uint) (*models.Hotel, error) {
	var hotel models.Hotel
	err := r.db.Preload("HotelChain").Preload("Rooms").Preload("Reviews").First(&hotel, id).Error
	return &hotel, err
}

// --- Room ---

type roomRepo struct{ db *gorm.DB }

func NewRoomRepository(db *gorm.DB) RoomRepository { return &roomRepo{db: db} }

func (r *roomRepo) FindAll() ([]models.Room, error) {
	var rooms []models.Room
	return rooms, r.db.Preload("Hotel").Preload("Hotel.HotelChain").Find(&rooms).Error
}

func (r *roomRepo) FindByID(id uint) (*models.Room, error) {
	var room models.Room
	return &room, r.db.Preload("Hotel").First(&room, id).Error
}

func (r *roomRepo) FindByHotelID(hotelID uint) ([]models.Room, error) {
	var rooms []models.Room
	return rooms, r.db.Where("hotel_id = ?", hotelID).Find(&rooms).Error
}

func (r *roomRepo) Create(room *models.Room) error {
	return r.db.Create(room).Error
}

// --- Review ---

type reviewRepo struct{ db *gorm.DB }

func NewReviewRepository(db *gorm.DB) ReviewRepository { return &reviewRepo{db: db} }

func (r *reviewRepo) FindByHotelID(hotelID uint) ([]models.Review, error) {
	var reviews []models.Review
	return reviews, r.db.Where("hotel_id = ?", hotelID).Find(&reviews).Error
}

func (r *reviewRepo) Create(review *models.Review) error {
	return r.db.Create(review).Error
}

// --- Reservation ---

type reservationRepo struct{ db *gorm.DB }

func NewReservationRepository(db *gorm.DB) ReservationRepository { return &reservationRepo{db: db} }

func (r *reservationRepo) FindAll() ([]models.Reservation, error) {
	var reservations []models.Reservation
	return reservations, r.db.Preload("Hotel").Preload("Room").Order("created_at desc").Find(&reservations).Error
}

func (r *reservationRepo) FindByID(id uint) (*models.Reservation, error) {
	var reservation models.Reservation
	err := r.db.Preload("Hotel").Preload("Hotel.HotelChain").Preload("Room").First(&reservation, id).Error
	return &reservation, err
}

func (r *reservationRepo) Create(reservation *models.Reservation) error {
	return r.db.Create(reservation).Error
}

func (r *reservationRepo) Update(reservation *models.Reservation) error {
	return r.db.Save(reservation).Error
}

func (r *reservationRepo) Delete(id uint) error {
	return r.db.Delete(&models.Reservation{}, id).Error
}
