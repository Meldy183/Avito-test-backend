package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"

	"github.com/avito-internships/test-backend-1-Meldy183/internal/config"
	"github.com/avito-internships/test-backend-1-Meldy183/internal/handler"
	"github.com/avito-internships/test-backend-1-Meldy183/internal/service"
	pgstore "github.com/avito-internships/test-backend-1-Meldy183/internal/storage/postgres"
	"github.com/avito-internships/test-backend-1-Meldy183/migrations"
	"github.com/avito-internships/test-backend-1-Meldy183/pkg/logger"
)

func main() {
	cfg, err := config.New("config/config.yaml")
	if err != nil {
		fmt.Fprintf(os.Stderr, "load config: %v\n", err)
		os.Exit(1)
	}

	log := logger.New(cfg.Env)
	ctx := logger.WithLogger(context.Background(), log)

	err = migrations.Run(cfg.DB.DSN())
	if err != nil {
		log.Error(ctx, "migrations failed", zap.Error(err))
		os.Exit(1)
	}

	pool, err := pgstore.Connect(ctx, cfg.DB.DSN())
	if err != nil {
		log.Error(ctx, "db connect failed", zap.Error(err))
		os.Exit(1)
	}
	defer pool.Close()

	userRepo := pgstore.NewUserRepo(pool)
	roomRepo := pgstore.NewRoomRepo(pool)
	scheduleRepo := pgstore.NewScheduleRepo(pool)
	slotRepo := pgstore.NewSlotRepo(pool)
	bookingRepo := pgstore.NewBookingRepo(pool)

	authSvc := service.NewAuthService(userRepo, cfg.JWT.Secret, cfg.JWT.TTL)
	roomSvc := service.NewRoomService(roomRepo)
	scheduleSvc := service.NewScheduleService(scheduleRepo, roomRepo)
	slotSvc := service.NewSlotService(slotRepo, scheduleRepo, roomRepo)
	conferenceSvc := &service.StubConferenceService{}
	bookingSvc := service.NewBookingService(bookingRepo, slotRepo, conferenceSvc)

	router := handler.NewRouter(
		cfg.JWT.Secret,
		handler.NewAuthHandler(authSvc),
		handler.NewRoomHandler(roomSvc),
		handler.NewScheduleHandler(scheduleSvc),
		handler.NewSlotHandler(slotSvc),
		handler.NewBookingHandler(bookingSvc),
	)

	const (
		httpTimeout     = 10 * time.Second
		shutdownTimeout = 5 * time.Second
	)
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  httpTimeout,
		WriteTimeout: httpTimeout,
	}

	go func() {
		log.Info(ctx, "server started", zap.Int("port", cfg.Server.Port))
		if serveErr := srv.ListenAndServe(); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			log.Error(ctx, "server error", zap.Error(serveErr))
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if shutdownErr := srv.Shutdown(shutdownCtx); shutdownErr != nil {
		log.Error(ctx, "graceful shutdown failed", zap.Error(shutdownErr))
	}
	log.Info(ctx, "server stopped")
}
