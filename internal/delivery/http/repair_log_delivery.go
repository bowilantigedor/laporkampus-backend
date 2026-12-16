package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	"laporkampus-backend/internal/domain"
)

type RepairLogDelivery struct {
	uc domain.RepairLogUsecase
}

func NewRepairLogDelivery(uc domain.RepairLogUsecase) *RepairLogDelivery {
	return &RepairLogDelivery{uc: uc}
}

func (d *RepairLogDelivery) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/repair-logs", d.addLog)
	mux.HandleFunc("GET /api/v1/reports/{id}/repair-logs", d.getByReportID)
}

func (d *RepairLogDelivery) addLog(w http.ResponseWriter, r *http.Request) {
	var input domain.CreateRepairLogInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		WriteError(w, domain.ErrInvalidInput)
		return
	}

	entry, err := d.uc.AddLog(r.Context(), input)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, APIResponse{
		Success: true,
		Message: "log perbaikan berhasil dicatat",
		Data:    entry,
	})
}

func (d *RepairLogDelivery) getByReportID(w http.ResponseWriter, r *http.Request) {
	reportID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		WriteError(w, domain.ErrInvalidInput)
		return
	}

	logs, err := d.uc.GetByReportID(r.Context(), reportID)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, APIResponse{Success: true, Data: logs})
}
