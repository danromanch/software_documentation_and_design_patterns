package dal

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"

	"booking-platform/internal/models"
)

type csvReaderImpl struct{}

func NewCSVReader() CSVReader {
	return &csvReaderImpl{}
}

func (r *csvReaderImpl) ReadAll(filePath string) ([]models.CSVRecord, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("opening csv file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.LazyQuotes = true

	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("reading csv header: %w", err)
	}
	_ = header

	rows, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("reading csv rows: %w", err)
	}

	records := make([]models.CSVRecord, 0, len(rows))
	for i, row := range rows {
		if len(row) < 18 {
			return nil, fmt.Errorf("row %d: expected at least 18 columns, got %d", i+2, len(row))
		}

		rec, err := parseRow(row)
		if err != nil {
			return nil, fmt.Errorf("row %d: %w", i+2, err)
		}
		records = append(records, rec)
	}

	return records, nil
}

func parseRow(row []string) (models.CSVRecord, error) {
	var rec models.CSVRecord

	rec.ChainName = strings.TrimSpace(row[0])
	rec.ChainCountry = strings.TrimSpace(row[1])
	rec.ChainAPIKey = strings.TrimSpace(row[2])

	rec.HotelName = strings.TrimSpace(row[3])
	starRating, err := strconv.Atoi(strings.TrimSpace(row[4]))
	if err != nil {
		return rec, fmt.Errorf("parsing star_rating: %w", err)
	}
	rec.StarRating = starRating
	rec.City = strings.TrimSpace(row[5])
	rec.Address = strings.TrimSpace(row[6])
	rec.HotelStatus = strings.TrimSpace(row[7])

	rec.RoomType = strings.TrimSpace(row[8])
	floor, err := strconv.Atoi(strings.TrimSpace(row[9]))
	if err != nil {
		return rec, fmt.Errorf("parsing room_floor: %w", err)
	}
	rec.RoomFloor = floor
	price, err := strconv.ParseFloat(strings.TrimSpace(row[10]), 64)
	if err != nil {
		return rec, fmt.Errorf("parsing price_per_night: %w", err)
	}
	rec.PricePerNight = price

	rating, err := strconv.ParseFloat(strings.TrimSpace(row[11]), 64)
	if err != nil {
		return rec, fmt.Errorf("parsing review_rating: %w", err)
	}
	rec.ReviewRating = rating
	setup, err := strconv.ParseFloat(strings.TrimSpace(row[12]), 64)
	if err != nil {
		return rec, fmt.Errorf("parsing review_setup: %w", err)
	}
	rec.ReviewSetup = setup

	rec.CheckIn = strings.TrimSpace(row[13])
	rec.CheckOut = strings.TrimSpace(row[14])
	totalPrice, err := strconv.ParseFloat(strings.TrimSpace(row[15]), 64)
	if err != nil {
		return rec, fmt.Errorf("parsing total_price: %w", err)
	}
	rec.TotalPrice = totalPrice
	guestCount, err := strconv.Atoi(strings.TrimSpace(row[16]))
	if err != nil {
		return rec, fmt.Errorf("parsing guest_count: %w", err)
	}
	rec.GuestCount = guestCount
	rec.CreatedBy = strings.TrimSpace(row[17])

	return rec, nil
}
