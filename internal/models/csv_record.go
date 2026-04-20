package models

// CSVRecord represents a single denormalized row from the CSV file.
type CSVRecord struct {
	// Hotel chain
	ChainName    string
	ChainCountry string
	ChainAPIKey  string

	// Hotel
	HotelName   string
	StarRating  int
	City        string
	Address     string
	HotelStatus string

	// Room
	RoomType      string
	RoomFloor     int
	PricePerNight float64

	// Review
	ReviewRating float64
	ReviewSetup  float64

	// Reservation
	CheckIn    string
	CheckOut   string
	TotalPrice float64
	GuestCount int
	CreatedBy  string
}
