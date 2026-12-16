package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	"laporkampus-backend/internal/domain"
)

type FacilityDelivery struct {
	uc domain.FacilityUsecase
}

func NewFacilityDelivery(uc domain.FacilityUsecase) *FacilityDelivery {
	return &FacilityDelivery{uc: uc}
}

func (d *FacilityDelivery) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/facilities", d.create)
	mux.HandleFunc("GET /api/v1/facilities", d.list)
	mux.HandleFunc("GET /api/v1/facilities/{id}", d.getByID)
	mux.HandleFunc("PATCH /api/v1/facilities/{id}/condition", d.updateCondition)
}

func (d *FacilityDelivery) create(w http.ResponseWriter, r *http.Request) {
	var input domain.CreateFacilityInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		WriteError(w, domain.ErrInvalidInput)
		return
	}

	facility, err := d.uc.Create(r.Context(), input)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, APIResponse{
		Success: true,
		Message: "fasilitas berhasil ditambahkan",
		Data:    facility,
	})
}

func (d *FacilityDelivery) list(w http.ResponseWriter, r *http.Request) {
	facilities, err := d.uc.List(r.Context())
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, APIResponse{Success: true, Data: facilities})
}

func (d *FacilityDelivery) getByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		WriteError(w, domain.ErrInvalidInput)
		return
	}

	facility, err := d.uc.GetByID(r.Context(), id)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, APIResponse{Success: true, Data: facility})
}

func (d *FacilityDelivery) updateCondition(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		WriteError(w, domain.ErrInvalidInput)
		return
	}

	var body struct {
		Condition string `json:"condition"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		WriteError(w, domain.ErrInvalidInput)
		return
	}

	if err := d.uc.UpdateCondition(r.Context(), id, body.Condition); err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, APIResponse{Success: true, Message: "kondisi fasilitas diperbarui"})
}
