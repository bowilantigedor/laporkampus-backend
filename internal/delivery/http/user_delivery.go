package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	"laporkampus-backend/internal/domain"
)

type UserDelivery struct {
	uc domain.UserUsecase
}

func NewUserDelivery(uc domain.UserUsecase) *UserDelivery {
	return &UserDelivery{uc: uc}
}

func (d *UserDelivery) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/users", d.create)
	mux.HandleFunc("GET /api/v1/users", d.list)
	mux.HandleFunc("GET /api/v1/users/{id}", d.getByID)
}

func (d *UserDelivery) create(w http.ResponseWriter, r *http.Request) {
	var input domain.CreateUserInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		WriteError(w, domain.ErrInvalidInput)
		return
	}

	user, err := d.uc.Register(r.Context(), input)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusCreated, APIResponse{
		Success: true,
		Message: "pengguna berhasil didaftarkan",
		Data:    user,
	})
}

func (d *UserDelivery) list(w http.ResponseWriter, r *http.Request) {
	users, err := d.uc.List(r.Context())
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, APIResponse{Success: true, Data: users})
}

func (d *UserDelivery) getByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		WriteError(w, domain.ErrInvalidInput)
		return
	}

	user, err := d.uc.GetByID(r.Context(), id)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, APIResponse{Success: true, Data: user})
}
