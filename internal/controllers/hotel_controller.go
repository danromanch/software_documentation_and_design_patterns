package controllers

import (
	"html/template"
	"net/http"

	"booking-mvc/internal/bll"
)

type HotelController struct {
	svc   *bll.HotelService
	tmpls map[string]*template.Template
}

func NewHotelController(svc *bll.HotelService, tmpls map[string]*template.Template) *HotelController {
	return &HotelController{svc: svc, tmpls: tmpls}
}

func (c *HotelController) Index(w http.ResponseWriter, r *http.Request) {
	hotels, err := c.svc.GetAll()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	render(w, c.tmpls, "hotels/index", map[string]any{
		"Title":  "Hotels",
		"Hotels": hotels,
	})
}

func (c *HotelController) Show(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	hotel, err := c.svc.GetByID(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	render(w, c.tmpls, "hotels/show", map[string]any{
		"Title":         hotel.Name,
		"Hotel":         hotel,
		"AverageRating": c.svc.GetAverageRating(hotel),
	})
}
