package main

import (
	"encoding/csv"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"time"
)

const totalRows = 1200

var hotelChains = []struct {
	Name, Country, APIKey string
}{
	{"Marriott International", "USA", "mk-api-001"},
	{"Hilton Worldwide", "USA", "hw-api-002"},
	{"InterContinental Hotels", "UK", "ih-api-003"},
	{"Accor Hotels", "France", "ah-api-004"},
	{"Hyatt Hotels", "USA", "hh-api-005"},
	{"Wyndham Hotels", "USA", "wh-api-006"},
	{"Radisson Hotel Group", "Belgium", "rg-api-007"},
	{"Best Western", "USA", "bw-api-008"},
	{"Four Seasons", "Canada", "fs-api-009"},
	{"Mandarin Oriental", "Hong Kong", "mo-api-010"},
}

var locations = []struct {
	City    string
	Address string
}{
	{"New York", "350 5th Ave"},
	{"New York", "768 Broadway"},
	{"Los Angeles", "100 Universal City Plaza"},
	{"Los Angeles", "6801 Hollywood Blvd"},
	{"London", "1 Knightsbridge"},
	{"London", "45 Park Lane"},
	{"Paris", "228 Rue de Rivoli"},
	{"Paris", "15 Place Vendome"},
	{"Tokyo", "2-10-3 Nagatacho"},
	{"Tokyo", "1-8-1 Uchisaiwaicho"},
	{"Berlin", "Unter den Linden 77"},
	{"Berlin", "Potsdamer Platz 3"},
	{"Barcelona", "Passeig de Gracia 38"},
	{"Rome", "Via Veneto 72"},
	{"Sydney", "1 Martin Place"},
	{"Dubai", "Sheikh Zayed Rd"},
}

var hotelPrefixes = []string{
	"Grand", "Royal", "Palace", "Imperial", "Luxury", "Premier",
	"Prestige", "Elite", "Classic", "Heritage", "Majestic", "Crown",
}

var roomTypes = []string{
	"Standard Single", "Standard Double", "Deluxe Double", "Twin Room",
	"Superior Suite", "Family Room", "Executive Suite", "Presidential Suite",
	"Studio", "Penthouse",
}

var firstNames = []string{
	"James", "Maria", "John", "Anna", "Robert", "Elena", "Michael", "Sophie",
	"David", "Laura", "Daniel", "Emma", "Thomas", "Olivia", "Richard", "Isabella",
	"Charles", "Mia", "William", "Charlotte", "Alexander", "Amelia", "Benjamin", "Harper",
	"Henry", "Evelyn", "Sebastian", "Abigail", "Jack", "Emily", "Lucas", "Aria",
	"Liam", "Chloe", "Noah", "Zoe", "Ethan", "Lily", "Mason", "Grace",
}

var lastNames = []string{
	"Smith", "Johnson", "Williams", "Brown", "Jones", "Garcia", "Miller", "Davis",
	"Rodriguez", "Martinez", "Hernandez", "Lopez", "Gonzalez", "Wilson", "Anderson",
	"Thomas", "Taylor", "Moore", "Jackson", "Martin", "Lee", "Perez", "Thompson",
	"White", "Harris", "Sanchez", "Clark", "Ramirez", "Lewis", "Robinson",
}

var statuses = []string{"active", "active", "active", "active", "maintenance"}

func main() {
	outputPath := "data/bookings.csv"
	if len(os.Args) > 1 {
		outputPath = os.Args[1]
	}

	file, err := os.Create(outputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	header := []string{
		"chain_name", "chain_country", "chain_api_key",
		"hotel_name", "star_rating", "city", "address", "hotel_status",
		"room_type", "room_floor", "price_per_night",
		"review_rating", "review_setup",
		"check_in", "check_out", "total_price", "guest_count", "created_by",
	}
	if err := writer.Write(header); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing header: %v\n", err)
		os.Exit(1)
	}

	rng := rand.New(rand.NewSource(42))
	baseDate := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)

	for i := 0; i < totalRows; i++ {
		chain := hotelChains[rng.Intn(len(hotelChains))]
		loc := locations[rng.Intn(len(locations))]
		hotelName := fmt.Sprintf("%s %s %s", chain.Name, hotelPrefixes[rng.Intn(len(hotelPrefixes))], loc.City)
		stars := 3 + rng.Intn(3)
		status := statuses[rng.Intn(len(statuses))]

		rt := roomTypes[rng.Intn(len(roomTypes))]
		floor := 1 + rng.Intn(10)
		pricePerNight := 50.0 + float64(rng.Intn(450)) + float64(rng.Intn(100))/100.0

		rating := 5.0 + float64(rng.Intn(50))/10.0
		setup := 5.0 + float64(rng.Intn(50))/10.0

		checkInOffset := rng.Intn(365)
		checkIn := baseDate.AddDate(0, 0, checkInOffset)
		nights := 1 + rng.Intn(14)
		checkOut := checkIn.AddDate(0, 0, nights)
		totalPrice := pricePerNight * float64(nights)
		guestCount := 1 + rng.Intn(4)
		createdBy := fmt.Sprintf("%s %s", firstNames[rng.Intn(len(firstNames))], lastNames[rng.Intn(len(lastNames))])

		row := []string{
			chain.Name, chain.Country, chain.APIKey,
			hotelName, strconv.Itoa(stars), loc.City, loc.Address, status,
			rt, strconv.Itoa(floor), fmt.Sprintf("%.2f", pricePerNight),
			fmt.Sprintf("%.1f", rating), fmt.Sprintf("%.1f", setup),
			checkIn.Format("2006-01-02"), checkOut.Format("2006-01-02"),
			fmt.Sprintf("%.2f", totalPrice), strconv.Itoa(guestCount), createdBy,
		}

		if err := writer.Write(row); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing row %d: %v\n", i+1, err)
			os.Exit(1)
		}
	}

	fmt.Printf("Generated %d rows to %s\n", totalRows, outputPath)
}
