package controllers

import (
	"html/template"
	"net/http"
	"strconv"
	"time"

	"booking-mvc/internal/bll"
	"booking-mvc/internal/models"
)

type ReservationController struct {
	svc     *bll.ReservationService
	roomSvc *bll.RoomService
	tmpls   map[string]*template.Template
}

func NewReservationController(svc *bll.ReservationService, roomSvc *bll.RoomService, tmpls map[string]*template.Template) *ReservationController {
	return &ReservationController{svc: svc, roomSvc: roomSvc, tmpls: tmpls}
}

func (c *ReservationController) Index(w http.ResponseWriter, r *http.Request) {
	reservations, err := c.svc.GetAll()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	render(w, c.tmpls, "reservations/index", map[string]any{
		"Title":        "Reservations",
		"Reservations": reservations,
	})
}

func (c *ReservationController) Show(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	reservation, err := c.svc.GetByID(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	render(w, c.tmpls, "reservations/show", map[string]any{
		"Title":       "Reservation #" + strconv.Itoa(int(id)),
		"Reservation": reservation,
	})
}

func (c *ReservationController) New(w http.ResponseWriter, r *http.Request) {
	rooms, _ := c.roomSvc.GetAll()
	render(w, c.tmpls, "reservations/form", map[string]any{
		"Title": "New Reservation",
		"Rooms": rooms,
	})
}

func (c *ReservationController) Create(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	roomID, _ := strconv.ParseUint(r.FormValue("room_id"), 10, 64)
	checkIn, _ := time.Parse("2006-01-02", r.FormValue("check_in"))
	checkOut, _ := time.Parse("2006-01-02", r.FormValue("check_out"))
	guestCount, _ := strconv.Atoi(r.FormValue("guest_count"))
	if guestCount < 1 {
		guestCount = 1
	}

	room, err := c.roomSvc.GetByID(uint(roomID))
	if err != nil {
		c.renderFormError(w, nil, "Selected room not found.")
		return
	}

	reservation := &models.Reservation{
		GuestName:  r.FormValue("guest_name"),
		RoomID:     uint(roomID),
		HotelID:    room.HotelID,
		CheckIn:    checkIn,
		CheckOut:   checkOut,
		GuestCount: guestCount,
		Status:     r.FormValue("status"),
	}

	if err := c.svc.Create(reservation); err != nil {
		c.renderFormError(w, nil, err.Error())
		return
	}
	http.Redirect(w, r, "/reservations", http.StatusSeeOther)
}

func (c *ReservationController) Edit(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	reservation, err := c.svc.GetByID(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	rooms, _ := c.roomSvc.GetAll()
	render(w, c.tmpls, "reservations/form", map[string]any{
		"Title":       "Edit Reservation",
		"Reservation": reservation,
		"Rooms":       rooms,
	})
}

func (c *ReservationController) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	reservation, err := c.svc.GetByID(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	roomID, _ := strconv.ParseUint(r.FormValue("room_id"), 10, 64)
	checkIn, _ := time.Parse("2006-01-02", r.FormValue("check_in"))
	checkOut, _ := time.Parse("2006-01-02", r.FormValue("check_out"))
	guestCount, _ := strconv.Atoi(r.FormValue("guest_count"))
	if guestCount < 1 {
		guestCount = 1
	}

	room, err := c.roomSvc.GetByID(uint(roomID))
	if err != nil {
		c.renderFormError(w, reservation, "Selected room not found.")
		return
	}

	reservation.GuestName = r.FormValue("guest_name")
	reservation.RoomID = uint(roomID)
	reservation.HotelID = room.HotelID
	reservation.CheckIn = checkIn
	reservation.CheckOut = checkOut
	reservation.GuestCount = guestCount
	reservation.Status = r.FormValue("status")

	if err := c.svc.Update(reservation); err != nil {
		c.renderFormError(w, reservation, err.Error())
		return
	}
	http.Redirect(w, r, "/reservations", http.StatusSeeOther)
}

func (c *ReservationController) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if err := c.svc.Delete(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/reservations", http.StatusSeeOther)
}

func (c *ReservationController) renderFormError(w http.ResponseWriter, reservation *models.Reservation, errMsg string) {
	rooms, _ := c.roomSvc.GetAll()
	title := "New Reservation"
	if reservation != nil {
		title = "Edit Reservation"
	}
	render(w, c.tmpls, "reservations/form", map[string]any{
		"Title":       title,
		"Reservation": reservation,
		"Rooms":       rooms,
		"Error":       errMsg,
	})
}
