package bll

import (
	"booking-mvc/internal/dal"
	"booking-mvc/internal/models"
)

type HotelService struct {
	repo dal.HotelRepository
}

func NewHotelService(repo dal.HotelRepository) *HotelService {
	return &HotelService{repo: repo}
}

func (s *HotelService) GetAll() ([]models.Hotel, error) {
	return s.repo.FindAll()
}

func (s *HotelService) GetByID(id uint) (*models.Hotel, error) {
	return s.repo.FindByID(id)
}

func (s *HotelService) GetAverageRating(hotel *models.Hotel) float64 {
	if len(hotel.Reviews) == 0 {
		return 0
	}
	var total float64
	for _, r := range hotel.Reviews {
		total += r.Rating
	}
	return total / float64(len(hotel.Reviews))
}
