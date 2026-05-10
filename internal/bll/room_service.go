package bll

import (
	"booking-mvc/internal/dal"
	"booking-mvc/internal/models"
)

type RoomService struct {
	repo dal.RoomRepository
}

func NewRoomService(repo dal.RoomRepository) *RoomService {
	return &RoomService{repo: repo}
}

func (s *RoomService) GetAll() ([]models.Room, error) {
	return s.repo.FindAll()
}

func (s *RoomService) GetByID(id uint) (*models.Room, error) {
	return s.repo.FindByID(id)
}

func (s *RoomService) GetByHotelID(hotelID uint) ([]models.Room, error) {
	return s.repo.FindByHotelID(hotelID)
}
