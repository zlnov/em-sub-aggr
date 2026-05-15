package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	httpSwagger "github.com/swaggo/http-swagger/v2"
	_ "github.com/zlnov/em-sub-aggr/docs"
	"github.com/zlnov/em-sub-aggr/internal/config"
	"github.com/zlnov/em-sub-aggr/internal/postgres"
	"github.com/zlnov/em-sub-aggr/internal/repository"
	trhttp "github.com/zlnov/em-sub-aggr/internal/transport/http"
)

func main() {
	// 1. Конфигурация
	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to load config")
	}

	// 2. Логгер
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stdout})

	// 2. Миграции
	if err := postgres.RunMigrations(cfg.DBURL); err != nil {
		log.Fatal().Err(err).Msg("failed to run migrations")
	}
	// 3. БД
	pool, err := repository.NewPGXPool(cfg.DBURL)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to create db pool")
	}
	defer pool.Close()

	// 4. Маршрутизатор
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	// Request logging and recovery middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{AllowedOrigins: []string{"*"}}))

	// 5. Роуты
	trhttp.RegisterRoutes(r, pool)
	// Swagger графический интерфейс
	r.Get("/swagger/{param}", httpSwagger.WrapHandler)

	// 6. Сервер
	srv := &http.Server{
		Addr:    ":" + cfg.ServerPort,
		Handler: r,
	}

	// логируем параметры запуска сервера
	log.Info().
		Str("port", cfg.ServerPort).
		Str("address", "http://localhost:"+cfg.ServerPort).
		Str("swagger", "http://localhost:"+cfg.ServerPort+"/swagger/index.html").
		Msg("starting HTTP server")

	go func() {
		log.Info().Msg("HTTP server is running")

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("listen and serve")
		}
	}()

	// 7. Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal().Err(err).Msg("server shutdown")
	}

	log.Info().Msg("server gracefully stopped")
}
