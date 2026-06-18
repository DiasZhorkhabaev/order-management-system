package main

import (
	"log"
	"net/http"

	"order-management-system/config"
	"order-management-system/database"
	"order-management-system/internal/handlers"
	"order-management-system/internal/middleware"
	"order-management-system/internal/repository"
	"order-management-system/internal/service"
)

func main() {

	cfg := config.LoadConfig()

	db, err := database.ConnectDB(cfg)

	if err != nil {
		log.Fatal("Database connection error:", err)
	}

	userRepo := repository.NewUserRepository(db)

	authService := service.NewAuthService(
		userRepo,
		cfg,
	)

	authHandler := handlers.NewAuthHandler(authService)

	defer db.Close()

	log.Println("Connected to PostgreSQL")

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	http.HandleFunc(
		"/profile",
		middleware.JWTMiddleware(
			cfg.JWTSecret,
			func(w http.ResponseWriter, r *http.Request) {
				w.Write([]byte("Protected route"))
			},
		),
	)

	log.Printf("Server started on :%s", cfg.ServerPort)

	http.HandleFunc("/register", authHandler.Register)
	http.HandleFunc("/login", authHandler.Login)

	err = http.ListenAndServe(":"+cfg.ServerPort, nil)

	if err != nil {
		log.Fatal(err)
	}

}
