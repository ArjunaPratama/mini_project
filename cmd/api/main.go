package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	htp "mini_project/internal/handler/http"
	repo "mini_project/internal/infra"
	uc "mini_project/internal/usecase"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
)

func main() {
	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		// Fallback untuk development
		dsn = "postgres://postgres:password@localhost:5432/mini_project_golang?sslmode=disable"
	}

	// OPSI 2: Atau hardcode langsung (untuk development saja)
	// dsn := "postgres://postgres:password@localhost:5432/mini_project_golang?sslmode=disable"

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Test koneksi database
	if err := db.Ping(); err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	repoPG := repo.NewProductRepoPG(db)
	usecase := uc.NewProductUsecase(repoPG)
	handler := htp.NewProductHandler(usecase)

	r := mux.NewRouter()
	r.HandleFunc("/products", handler.Create).Methods("POST")
	r.HandleFunc("/products", handler.GetAll).Methods("GET")
	r.HandleFunc("/products/{id:[0-9]+}", handler.GetByID).Methods("GET")
	// ... other routes

	srv := &http.Server{
		Addr:         ":8080",
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Println("server start :8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	// graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
	log.Println("server exiting")
}
