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

	"order-management-system/config"
	"order-management-system/database"
	"order-management-system/internal/handlers"
	"order-management-system/internal/logger"
	"order-management-system/internal/middleware"
	"order-management-system/internal/repository"
	"order-management-system/internal/service"
	"order-management-system/internal/worker"
)

func main() {

	cfg := config.LoadConfig()

	if err := logger.InitLogger(); err != nil {
		log.Fatal(err)
	}

	var db *sql.DB
	var err error

	for i := 1; i <= 10; i++ {

		db, err = database.ConnectDB(cfg)

		if err == nil {
			break
		}

		log.Printf(
			"Waiting for database... attempt %d/10",
			i,
		)

		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatal(
			"Database connection error:",
			err,
		)
	}

	userRepo := repository.NewUserRepository(db)

	orderRepo := repository.NewOrderRepository(db)

	orderService := service.NewOrderService(orderRepo)

	orderWorker := worker.NewOrderWorker()

	orderWorker.Start()

	orderHandler := handlers.NewOrderHandler(
		orderService,
		orderWorker,
	)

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
		"/orders",
		middleware.JWTMiddleware(
			cfg.JWTSecret,
			func(w http.ResponseWriter, r *http.Request) {

				if r.Method == http.MethodPost {
					orderHandler.Create(w, r)
					return
				}

				if r.Method == http.MethodGet {
					orderHandler.GetAll(w, r)
					return
				}

				http.Error(
					w,
					"method not allowed",
					http.StatusMethodNotAllowed,
				)
			},
		),
	)

	http.HandleFunc(
		"/orders/",
		middleware.JWTMiddleware(
			cfg.JWTSecret,
			func(w http.ResponseWriter, r *http.Request) {

				if r.Method == http.MethodGet {
					orderHandler.GetByID(w, r)
					return
				}

				if r.Method == http.MethodPut {
					orderHandler.UpdateStatus(w, r)
					return
				}

				if r.Method == http.MethodDelete {
					orderHandler.Delete(w, r)
					return
				}

				http.Error(
					w,
					"method not allowed",
					http.StatusMethodNotAllowed,
				)
			},
		),
	)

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

	server := &http.Server{
		Addr: ":" + cfg.ServerPort,
	}

	go func() {

		err := server.ListenAndServe()

		if err != nil &&
			err != http.ErrServerClosed {

			log.Fatal(err)
		}
	}()

	shutdown := make(chan os.Signal, 1)

	signal.Notify(
		shutdown,
		os.Interrupt,
		syscall.SIGTERM,
	)

	<-shutdown

	log.Println(
		"Received shutdown signal",
	)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	defer cancel()

	err = server.Shutdown(ctx)

	if err != nil {
		log.Fatal(err)
	}

	log.Println(
		"Shutdown completed",
	)

}
