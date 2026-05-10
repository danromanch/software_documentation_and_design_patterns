package controllers

import (
	"html/template"
	"net/http"

	"booking-mvc/internal/bll"
)

type RoomController struct {
	svc   *bll.RoomService
	tmpls map[string]*template.Template
}

func NewRoomController(svc *bll.RoomService, tmpls map[string]*template.Template) *RoomController {
	return &RoomController{svc: svc, tmpls: tmpls}
}

func (c *RoomController) Index(w http.ResponseWriter, r *http.Request) {
	rooms, err := c.svc.GetAll()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	render(w, c.tmpls, "rooms/index", map[string]any{
		"Title": "Rooms",
		"Rooms": rooms,
	})
}
