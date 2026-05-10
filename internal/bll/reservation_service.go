package bll

import (
	"math"
	"time"

	"booking-mvc/internal/dal"
	"booking-mvc/internal/models"
)

type ReservationService struct {
	repo     dal.ReservationRepository
	roomRepo dal.RoomRepository
}

func NewReservationService(repo dal.ReservationRepository, roomRepo dal.RoomRepository) *ReservationService {
	return &ReservationService{repo: repo, roomRepo: roomRepo}
}

func (s *ReservationService) GetAll() ([]models.Reservation, error) {
	return s.repo.FindAll()
}

func (s *ReservationService) GetByID(id uint) (*models.Reservation, error) {
	return s.repo.FindByID(id)
}

func (s *ReservationService) Create(r *models.Reservation) error {
	if r.TotalPrice == 0 {
		price, err := s.CalculatePrice(r.RoomID, r.CheckIn, r.CheckOut)
		if err == nil {
			r.TotalPrice = price
		}
	}
	return s.repo.Create(r)
}

func (s *ReservationService) Update(r *models.Reservation) error {
	price, err := s.CalculatePrice(r.RoomID, r.CheckIn, r.CheckOut)
	if err == nil {
		r.TotalPrice = price
	}
	return s.repo.Update(r)
}

func (s *ReservationService) Delete(id uint) error {
	return s.repo.Delete(id)
}

func (s *ReservationService) CalculatePrice(roomID uint, checkIn, checkOut time.Time) (float64, error) {
	room, err := s.roomRepo.FindByID(roomID)
	if err != nil {
		return 0, err
	}
	nights := checkOut.Sub(checkIn).Hours() / 24
	if nights <= 0 {
		nights = 1
	}
	return math.Round(room.PricePerNight*nights*100) / 100, nil
}
