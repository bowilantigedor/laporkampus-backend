package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	"laporkampus-backend/internal/domain"
)

type ReportDelivery struct {
	uc domain.ReportUsecase
}

func NewReportDelivery(uc domain.ReportUsecase) *ReportDelivery {
	return &ReportDelivery{uc: uc}
}

func (d *ReportDelivery) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/reports", d.create)
	mux.HandleFunc("GET /api/v1/reports", d.list)
	mux.HandleFunc("GET /api/v1/reports/{id}", d.getByID)
	mux.HandleFunc("PATCH /api/v1/reports/{id}/status", d.updateStatus)
	mux.HandleFunc("DELETE /api/v1/reports/{id}", d.delete)
}

func (d *ReportDelivery) create(w http.ResponseWriter, r *http.Request) {
	var input domain.CreateReportInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		WriteError(w, domain.ErrInvalidInput)
		return
	}

	report, err := d.uc.Create(r.Context(), input)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, APIResponse{
		Success: true,
		Message: "laporan berhasil dibuat",
		Data:    report,
	})
}

func (d *ReportDelivery) list(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	reports, err := d.uc.List(r.Context(), status)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, APIResponse{Success: true, Data: reports})
}

func (d *ReportDelivery) getByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		WriteError(w, domain.ErrInvalidInput)
		return
	}

	report, err := d.uc.GetByID(r.Context(), id)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, APIResponse{Success: true, Data: report})
}

func (d *ReportDelivery) updateStatus(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		WriteError(w, domain.ErrInvalidInput)
		return
	}

	var input domain.UpdateReportStatusInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		WriteError(w, domain.ErrInvalidInput)
		return
	}

	if err := d.uc.UpdateStatus(r.Context(), id, input); err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, APIResponse{Success: true, Message: "status laporan diperbarui"})
}

func (d *ReportDelivery) delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		WriteError(w, domain.ErrInvalidInput)
		return
	}

	if err := d.uc.Delete(r.Context(), id); err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, APIResponse{Success: true, Message: "laporan berhasil dihapus"})
}
