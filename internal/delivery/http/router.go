package http

import (
	"net/http"

	"laporkampus-backend/internal/domain"
)

func NewRouter(
	userUC domain.UserUsecase,
	facilityUC domain.FacilityUsecase,
	reportUC domain.ReportUsecase,
	repairLogUC domain.RepairLogUsecase,
) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, APIResponse{
			Success: true,
			Message: "LaporKampus API is running",
		})
	})

	NewUserDelivery(userUC).RegisterRoutes(mux)
	NewFacilityDelivery(facilityUC).RegisterRoutes(mux)
	NewReportDelivery(reportUC).RegisterRoutes(mux)
	NewRepairLogDelivery(repairLogUC).RegisterRoutes(mux)

	return LoggingMiddleware(CORSMiddleware(mux))
}
