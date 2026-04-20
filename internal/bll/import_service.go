package bll

import (
	"errors"
	"fmt"
	"log"
	"time"

	"booking-platform/internal/dal"
	"booking-platform/internal/models"

	"gorm.io/gorm"
)

type ImportService struct {
	csvReader    dal.CSVReader
	chains       dal.HotelChainRepository
	hotels       dal.HotelRepository
	rooms        dal.RoomRepository
	reviews      dal.ReviewRepository
	reservations dal.ReservationRepository
}

func NewImportService(
	csvReader dal.CSVReader,
	chains dal.HotelChainRepository,
	hotels dal.HotelRepository,
	rooms dal.RoomRepository,
	reviews dal.ReviewRepository,
	reservations dal.ReservationRepository,
) *ImportService {
	return &ImportService{
		csvReader:    csvReader,
		chains:       chains,
		hotels:       hotels,
		rooms:        rooms,
		reviews:      reviews,
		reservations: reservations,
	}
}

func (s *ImportService) ImportFromCSV(filePath string) error {
	records, err := s.csvReader.ReadAll(filePath)
	if err != nil {
		return fmt.Errorf("reading CSV: %w", err)
	}

	log.Printf("Read %d records from CSV", len(records))

	for i, rec := range records {
		if err := s.processRecord(i+1, rec); err != nil {
			return fmt.Errorf("processing record %d: %w", i+1, err)
		}

		if (i+1)%200 == 0 {
			log.Printf("Processed %d/%d records", i+1, len(records))
		}
	}

	log.Printf("Import complete: %d records processed", len(records))
	return nil
}

func (s *ImportService) processRecord(index int, rec models.CSVRecord) error {
	chain, err := s.getOrCreateChain(rec)
	if err != nil {
		return fmt.Errorf("chain: %w", err)
	}

	hotel, err := s.getOrCreateHotel(rec, chain.ID)
	if err != nil {
		return fmt.Errorf("hotel: %w", err)
	}

	room, err := s.getOrCreateRoom(rec, hotel.ID)
	if err != nil {
		return fmt.Errorf("room: %w", err)
	}

	if err := s.createReview(rec, hotel.ID); err != nil {
		return fmt.Errorf("review: %w", err)
	}

	if err := s.createReservation(index, rec, hotel.ID, room.ID); err != nil {
		return fmt.Errorf("reservation: %w", err)
	}

	return nil
}

func (s *ImportService) getOrCreateChain(rec models.CSVRecord) (*models.HotelChain, error) {
	existing, err := s.chains.FindByName(rec.ChainName)
	if err == nil {
		return existing, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	chain := &models.HotelChain{
		Name:    rec.ChainName,
		Country: rec.ChainCountry,
		APIKey:  rec.ChainAPIKey,
	}
	if err := s.chains.Create(chain); err != nil {
		return nil, err
	}
	return chain, nil
}

func (s *ImportService) getOrCreateHotel(rec models.CSVRecord, chainID uint) (*models.Hotel, error) {
	existing, err := s.hotels.FindByNameAndChain(rec.HotelName, chainID)
	if err == nil {
		return existing, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	hotel := &models.Hotel{
		Name:         rec.HotelName,
		StarRating:   rec.StarRating,
		City:         rec.City,
		Address:      rec.Address,
		Status:       rec.HotelStatus,
		HotelChainID: chainID,
	}
	if err := s.hotels.Create(hotel); err != nil {
		return nil, err
	}
	return hotel, nil
}

func (s *ImportService) getOrCreateRoom(rec models.CSVRecord, hotelID uint) (*models.Room, error) {
	existing, err := s.rooms.FindByHotelAndType(hotelID, rec.RoomType, rec.RoomFloor)
	if err == nil {
		return existing, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	room := &models.Room{
		Type:          rec.RoomType,
		Floor:         rec.RoomFloor,
		PricePerNight: rec.PricePerNight,
		HotelID:       hotelID,
	}
	if err := s.rooms.Create(room); err != nil {
		return nil, err
	}
	return room, nil
}

func (s *ImportService) createReview(rec models.CSVRecord, hotelID uint) error {
	review := &models.Review{
		Rating:  rec.ReviewRating,
		Setup:   rec.ReviewSetup,
		HotelID: hotelID,
	}
	return s.reviews.Create(review)
}

func (s *ImportService) createReservation(_ int, rec models.CSVRecord, hotelID, roomID uint) error {
	checkIn, err := time.Parse("2006-01-02", rec.CheckIn)
	if err != nil {
		return fmt.Errorf("parsing check_in date: %w", err)
	}
	checkOut, err := time.Parse("2006-01-02", rec.CheckOut)
	if err != nil {
		return fmt.Errorf("parsing check_out date: %w", err)
	}

	reservation := &models.Reservation{
		CheckIn:    checkIn,
		CheckOut:   checkOut,
		TotalPrice: rec.TotalPrice,
		GuestCount: rec.GuestCount,
		CreatedBy:  rec.CreatedBy,
		HotelID:    hotelID,
		RoomID:     roomID,
	}
	return s.reservations.Create(reservation)
}
