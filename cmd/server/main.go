
package main

import (
	"fmt"
	"log"
	"os"

	"booking-platform/internal/bll"
	"booking-platform/internal/dal"
	"booking-platform/internal/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	csvPath := "data/bookings.csv"
	dbPath := "data/booking.db"

	if len(os.Args) > 1 {
		csvPath = os.Args[1]
	}
	if len(os.Args) > 2 {
		dbPath = os.Args[2]
	}

	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err := db.AutoMigrate(
		&models.HotelChain{},
		&models.Hotel{},
		&models.Room{},
		&models.Review{},
		&models.Reservation{},
	); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	log.Println("Database migrated successfully")

	csvReader := dal.NewCSVReader()
	chainRepo := dal.NewHotelChainRepository(db)
	hotelRepo := dal.NewHotelRepository(db)
	roomRepo := dal.NewRoomRepository(db)
	reviewRepo := dal.NewReviewRepository(db)
	reservationRepo := dal.NewReservationRepository(db)

	importService := bll.NewImportService(
		csvReader,       // dal.CSVReader interface
		chainRepo,       // dal.HotelChainRepository interface
		hotelRepo,       // dal.HotelRepository interface
		roomRepo,        // dal.RoomRepository interface
		reviewRepo,      // dal.ReviewRepository interface
		reservationRepo, // dal.ReservationRepository interface
	)

	if err := importService.ImportFromCSV(csvPath); err != nil {
		log.Fatalf("Import failed: %v", err)
	}

	fmt.Println("Data imported successfully into", dbPath)
}
