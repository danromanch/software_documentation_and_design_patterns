package main

import (
	"html/template"
	"log"
	"net/http"
	"strings"
	"time"

	"booking-mvc/internal/bll"
	"booking-mvc/internal/controllers"
	"booking-mvc/internal/dal"
	"booking-mvc/internal/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	db, err := gorm.Open(sqlite.Open("data/booking.db"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		log.Fatalf("database connection: %v", err)
	}

	if err := db.AutoMigrate(
		&models.HotelChain{},
		&models.Hotel{},
		&models.Room{},
		&models.Review{},
		&models.Reservation{},
	); err != nil {
		log.Fatalf("migration: %v", err)
	}

	chainRepo := dal.NewHotelChainRepository(db)
	hotelRepo := dal.NewHotelRepository(db)
	roomRepo := dal.NewRoomRepository(db)
	reviewRepo := dal.NewReviewRepository(db)
	reservationRepo := dal.NewReservationRepository(db)

	seed(db, chainRepo, roomRepo, reviewRepo, reservationRepo)

	hotelSvc := bll.NewHotelService(hotelRepo)
	roomSvc := bll.NewRoomService(roomRepo)
	reservationSvc := bll.NewReservationService(reservationRepo, roomRepo)

	tmpls := loadTemplates()

	reservationCtrl := controllers.NewReservationController(reservationSvc, roomSvc, tmpls)
	hotelCtrl := controllers.NewHotelController(hotelSvc, tmpls)
	roomCtrl := controllers.NewRoomController(roomSvc, tmpls)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/reservations", http.StatusSeeOther)
	})

	mux.HandleFunc("GET /reservations", reservationCtrl.Index)
	mux.HandleFunc("GET /reservations/new", reservationCtrl.New)
	mux.HandleFunc("POST /reservations", reservationCtrl.Create)
	mux.HandleFunc("GET /reservations/{id}", reservationCtrl.Show)
	mux.HandleFunc("GET /reservations/{id}/edit", reservationCtrl.Edit)
	mux.HandleFunc("POST /reservations/{id}/update", reservationCtrl.Update)
	mux.HandleFunc("POST /reservations/{id}/delete", reservationCtrl.Delete)

	mux.HandleFunc("GET /hotels", hotelCtrl.Index)
	mux.HandleFunc("GET /hotels/{id}", hotelCtrl.Show)

	mux.HandleFunc("GET /rooms", roomCtrl.Index)

	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))

	log.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

func loadTemplates() map[string]*template.Template {
	funcMap := template.FuncMap{
		"stars": func(n int) string {
			return strings.Repeat("★", n) + strings.Repeat("☆", 5-n)
		},
		"add": func(a, b int) int { return a + b },
	}

	layout := "web/templates/layout.html"
	pages := map[string]string{
		"reservations/index": "web/templates/reservations/index.html",
		"reservations/show":  "web/templates/reservations/show.html",
		"reservations/form":  "web/templates/reservations/form.html",
		"hotels/index":       "web/templates/hotels/index.html",
		"hotels/show":        "web/templates/hotels/show.html",
		"rooms/index":        "web/templates/rooms/index.html",
	}

	tmpls := make(map[string]*template.Template)
	for name, page := range pages {
		t := template.Must(template.New("").Funcs(funcMap).ParseFiles(layout, page))
		tmpls[name] = t
	}
	return tmpls
}

func seed(db *gorm.DB, chainRepo dal.HotelChainRepository, roomRepo dal.RoomRepository, reviewRepo dal.ReviewRepository, reservationRepo dal.ReservationRepository) {
	count, _ := chainRepo.Count()
	if count > 0 {
		return
	}

	log.Println("Seeding database...")

	chains := []models.HotelChain{
		{Name: "Marriott International", Country: "USA", APIKey: "marriott-key-1234"},
		{Name: "Hilton Worldwide", Country: "USA", APIKey: "hilton-key-5678"},
		{Name: "Accor Group", Country: "France", APIKey: "accor-key-9012"},
	}
	for i := range chains {
		db.Create(&chains[i])
	}

	hotels := []models.Hotel{
		{Name: "Grand Marriott Kyiv", StarRating: 5, City: "Kyiv", Address: "вул. Хрещатик 1", Status: "active", HotelChainID: chains[0].ID},
		{Name: "Marriott Lviv", StarRating: 4, City: "Lviv", Address: "пл. Ринок 10", Status: "active", HotelChainID: chains[0].ID},
		{Name: "Hilton Kyiv", StarRating: 5, City: "Kyiv", Address: "вул. Велика Васильківська 55", Status: "active", HotelChainID: chains[1].ID},
		{Name: "Hampton Inn Odesa", StarRating: 3, City: "Odesa", Address: "пр. Шевченка 2", Status: "active", HotelChainID: chains[1].ID},
		{Name: "Novotel Kyiv City", StarRating: 4, City: "Kyiv", Address: "вул. Набережно-Хрещатицька 1", Status: "active", HotelChainID: chains[2].ID},
		{Name: "ibis Kharkiv", StarRating: 3, City: "Kharkiv", Address: "пр. Науки 3", Status: "active", HotelChainID: chains[2].ID},
	}
	for i := range hotels {
		db.Create(&hotels[i])
	}

	rooms := []models.Room{
		{Type: "Suite", Floor: 10, PricePerNight: 350, HotelID: hotels[0].ID},
		{Type: "Deluxe", Floor: 5, PricePerNight: 180, HotelID: hotels[0].ID},
		{Type: "Standard", Floor: 2, PricePerNight: 120, HotelID: hotels[0].ID},
		{Type: "Junior Suite", Floor: 8, PricePerNight: 280, HotelID: hotels[1].ID},
		{Type: "Double", Floor: 4, PricePerNight: 150, HotelID: hotels[1].ID},
		{Type: "Single", Floor: 2, PricePerNight: 90, HotelID: hotels[1].ID},
		{Type: "Presidential Suite", Floor: 15, PricePerNight: 500, HotelID: hotels[2].ID},
		{Type: "Executive", Floor: 10, PricePerNight: 250, HotelID: hotels[2].ID},
		{Type: "King", Floor: 6, PricePerNight: 160, HotelID: hotels[2].ID},
		{Type: "Standard King", Floor: 3, PricePerNight: 110, HotelID: hotels[3].ID},
		{Type: "Standard Double", Floor: 2, PricePerNight: 95, HotelID: hotels[3].ID},
		{Type: "Economy", Floor: 1, PricePerNight: 75, HotelID: hotels[3].ID},
		{Type: "Superior", Floor: 8, PricePerNight: 200, HotelID: hotels[4].ID},
		{Type: "Classic", Floor: 5, PricePerNight: 140, HotelID: hotels[4].ID},
		{Type: "Studio", Floor: 3, PricePerNight: 110, HotelID: hotels[4].ID},
		{Type: "Classic", Floor: 2, PricePerNight: 80, HotelID: hotels[5].ID},
		{Type: "Economy Double", Floor: 1, PricePerNight: 65, HotelID: hotels[5].ID},
		{Type: "Single", Floor: 1, PricePerNight: 55, HotelID: hotels[5].ID},
	}
	for i := range rooms {
		roomRepo.Create(&rooms[i])
	}

	reviews := []models.Review{
		{Rating: 9.2, Comment: "Excellent service and stunning views", HotelID: hotels[0].ID},
		{Rating: 8.8, Comment: "Great location in the heart of the city", HotelID: hotels[0].ID},
		{Rating: 9.0, Comment: "Wonderful stay in a beautiful historic city", HotelID: hotels[1].ID},
		{Rating: 8.5, Comment: "Good value, cozy atmosphere", HotelID: hotels[1].ID},
		{Rating: 9.5, Comment: "World-class facilities and amazing staff", HotelID: hotels[2].ID},
		{Rating: 9.1, Comment: "The presidential suite was breathtaking", HotelID: hotels[2].ID},
		{Rating: 7.8, Comment: "Clean and comfortable, good for the price", HotelID: hotels[3].ID},
		{Rating: 7.5, Comment: "Nice sea views, friendly staff", HotelID: hotels[3].ID},
		{Rating: 8.7, Comment: "Great riverside location, modern rooms", HotelID: hotels[4].ID},
		{Rating: 8.3, Comment: "Excellent breakfast included", HotelID: hotels[4].ID},
		{Rating: 7.2, Comment: "Basic but clean, great transport links", HotelID: hotels[5].ID},
		{Rating: 7.0, Comment: "Affordable option in the city center", HotelID: hotels[5].ID},
	}
	for i := range reviews {
		reviewRepo.Create(&reviews[i])
	}

	date := func(s string) time.Time {
		t, _ := time.Parse("2006-01-02", s)
		return t
	}

	reservations := []models.Reservation{
		{GuestName: "John Smith", RoomID: rooms[0].ID, HotelID: hotels[0].ID, CheckIn: date("2026-06-01"), CheckOut: date("2026-06-05"), TotalPrice: 1400, GuestCount: 2, Status: "confirmed"},
		{GuestName: "Mary Johnson", RoomID: rooms[2].ID, HotelID: hotels[0].ID, CheckIn: date("2026-06-10"), CheckOut: date("2026-06-12"), TotalPrice: 240, GuestCount: 1, Status: "confirmed"},
		{GuestName: "Robert Brown", RoomID: rooms[4].ID, HotelID: hotels[1].ID, CheckIn: date("2026-05-20"), CheckOut: date("2026-05-25"), TotalPrice: 750, GuestCount: 2, Status: "confirmed"},
		{GuestName: "Emma Wilson", RoomID: rooms[6].ID, HotelID: hotels[2].ID, CheckIn: date("2026-07-01"), CheckOut: date("2026-07-07"), TotalPrice: 3000, GuestCount: 2, Status: "confirmed"},
		{GuestName: "Michael Davis", RoomID: rooms[8].ID, HotelID: hotels[2].ID, CheckIn: date("2026-06-15"), CheckOut: date("2026-06-18"), TotalPrice: 480, GuestCount: 1, Status: "pending"},
		{GuestName: "Sarah Miller", RoomID: rooms[9].ID, HotelID: hotels[3].ID, CheckIn: date("2026-05-10"), CheckOut: date("2026-05-14"), TotalPrice: 440, GuestCount: 2, Status: "confirmed"},
		{GuestName: "James Taylor", RoomID: rooms[12].ID, HotelID: hotels[4].ID, CheckIn: date("2026-06-01"), CheckOut: date("2026-06-03"), TotalPrice: 400, GuestCount: 2, Status: "confirmed"},
		{GuestName: "Linda Anderson", RoomID: rooms[15].ID, HotelID: hotels[5].ID, CheckIn: date("2026-06-20"), CheckOut: date("2026-06-23"), TotalPrice: 240, GuestCount: 1, Status: "confirmed"},
		{GuestName: "David Thompson", RoomID: rooms[1].ID, HotelID: hotels[0].ID, CheckIn: date("2026-07-10"), CheckOut: date("2026-07-15"), TotalPrice: 900, GuestCount: 2, Status: "confirmed"},
		{GuestName: "Jennifer Garcia", RoomID: rooms[5].ID, HotelID: hotels[1].ID, CheckIn: date("2026-05-05"), CheckOut: date("2026-05-08"), TotalPrice: 270, GuestCount: 1, Status: "cancelled"},
		{GuestName: "Charles Martinez", RoomID: rooms[7].ID, HotelID: hotels[2].ID, CheckIn: date("2026-08-01"), CheckOut: date("2026-08-05"), TotalPrice: 1000, GuestCount: 1, Status: "confirmed"},
		{GuestName: "Patricia Robinson", RoomID: rooms[10].ID, HotelID: hotels[3].ID, CheckIn: date("2026-07-20"), CheckOut: date("2026-07-25"), TotalPrice: 475, GuestCount: 2, Status: "pending"},
		{GuestName: "Joseph Clark", RoomID: rooms[13].ID, HotelID: hotels[4].ID, CheckIn: date("2026-06-05"), CheckOut: date("2026-06-07"), TotalPrice: 280, GuestCount: 2, Status: "confirmed"},
		{GuestName: "Barbara Rodriguez", RoomID: rooms[16].ID, HotelID: hotels[5].ID, CheckIn: date("2026-05-15"), CheckOut: date("2026-05-18"), TotalPrice: 195, GuestCount: 2, Status: "confirmed"},
		{GuestName: "Thomas Lewis", RoomID: rooms[3].ID, HotelID: hotels[1].ID, CheckIn: date("2026-09-01"), CheckOut: date("2026-09-07"), TotalPrice: 1680, GuestCount: 3, Status: "confirmed"},
	}
	for i := range reservations {
		reservationRepo.Create(&reservations[i])
	}

	log.Println("Seeding complete.")
}
