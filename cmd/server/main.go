package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gamerant/backend/internal/config"
	"gamerant/backend/internal/handlers"
	"gamerant/backend/internal/middleware"
	"gamerant/backend/internal/repository"
	"gamerant/backend/internal/service"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	if err := runMigrations(cfg.DatabaseURL); err != nil {
		log.Fatalf("migrations: %v", err)
	}

	pool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db pool: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(context.Background()); err != nil {
		log.Fatalf("db ping: %v", err)
	}

	userRepo := repository.NewUserRepository(pool)
	tokenRepo := repository.NewRefreshTokenRepository(pool)
	postRepo := repository.NewPostRepository(pool)
	postLikeRepo := repository.NewPostLikeRepository(pool)

	authSvc := service.NewAuthService(cfg, userRepo, tokenRepo)
	postSvc := service.NewPostService(postRepo, postLikeRepo)
	jwtSvc := service.NewJWTService(cfg)

	authHandler := handlers.NewAuthHandler(cfg, authSvc)
	postHandler := handlers.NewPostHandler(postSvc)

	r := mux.NewRouter()
	r.Use(middleware.Logging)
	r.Use(middleware.CORS(cfg.CORSOrigin))
	r.Use(middleware.Auth(jwtSvc, userRepo))

	api := r.PathPrefix("/api").Subrouter()

	auth := api.PathPrefix("/auth").Subrouter()
	auth.HandleFunc("/register", authHandler.Register).Methods(http.MethodPost)
	auth.HandleFunc("/login", authHandler.Login).Methods(http.MethodPost)
	auth.HandleFunc("/me", authHandler.Me).Methods(http.MethodGet)
	auth.HandleFunc("/me", authHandler.UpdateMe).Methods(http.MethodPut)
	auth.HandleFunc("/me", authHandler.DeleteMe).Methods(http.MethodDelete)
	auth.HandleFunc("/refresh", authHandler.Refresh).Methods(http.MethodPost)
	auth.HandleFunc("/logout", authHandler.Logout).Methods(http.MethodPost)

	posts := api.PathPrefix("/posts").Subrouter()
	posts.HandleFunc("", postHandler.List).Methods(http.MethodGet)
	posts.HandleFunc("", postHandler.Create).Methods(http.MethodPost)
	posts.HandleFunc("/{id}", postHandler.Update).Methods(http.MethodPut)
	posts.HandleFunc("/{id}", postHandler.Delete).Methods(http.MethodDelete)
	posts.HandleFunc("/{id}/like", postHandler.Like).Methods(http.MethodPost)
	posts.HandleFunc("/{id}/like", postHandler.Unlike).Methods(http.MethodDelete)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.AppPort),
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("Server starting on :%d", cfg.AppPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("serve: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("shutdown: %v", err)
	}
	log.Println("Server stopped")
}

func runMigrations(databaseURL string) error {
	migrationsPath := os.Getenv("MIGRATIONS_PATH")
	if migrationsPath == "" {
		migrationsPath = "migrations"
	}
	m, err := migrate.New(
		"file://"+migrationsPath,
		databaseURL,
	)
	if err != nil {
		return fmt.Errorf("create migrate: %w", err)
	}
	defer m.Close()

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("migrate up: %w", err)
	}
	return nil
}
