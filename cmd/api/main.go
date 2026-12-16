package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/lib/pq"

	"laporkampus-backend/internal/config"
	httpdelivery "laporkampus-backend/internal/delivery/http"
	"laporkampus-backend/internal/infrastructure/database"
	pgrepo "laporkampus-backend/internal/repository/postgres"
	"laporkampus-backend/internal/usecase"
)

func main() {
	cfg := config.Load()

	db, err := database.NewPostgres(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("gagal inisialisasi database: %v", err)
	}
	defer db.Close()

	userRepo := pgrepo.NewUserRepository(db)
	facilityRepo := pgrepo.NewFacilityRepository(db)
	reportRepo := pgrepo.NewReportRepository(db)
	repairLogRepo := pgrepo.NewRepairLogRepository(db)

	userUC := usecase.NewUserUsecase(userRepo)
	facilityUC := usecase.NewFacilityUsecase(facilityRepo)
	reportUC := usecase.NewReportUsecase(reportRepo, userRepo, facilityRepo)
	repairLogUC := usecase.NewRepairLogUsecase(repairLogRepo, reportRepo, userRepo)

	router := httpdelivery.NewRouter(userUC, facilityUC, reportUC, repairLogUC)

	srv := &http.Server{
		Addr:         ":" + cfg.AppPort,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("LaporKampus server berjalan di http://localhost:%s", cfg.AppPort)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("Menutup server LaporKampus...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}
