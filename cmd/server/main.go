package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"

	"live-coding/internal/config"
	http_server "live-coding/internal/delivery/http"
	http_handler "live-coding/internal/delivery/http/handler"
	"live-coding/internal/domain/model"
	"live-coding/internal/repository"
	"live-coding/internal/usecase"
)

func main() {
	log.Println("Starting application...")

	cfg := config.LoadConfig()

	db, err := config.ConnectDB(cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v\n", err)
	}

	log.Println("Running database auto-migrations...")
	if err := db.AutoMigrate(&model.Wallet{}, &model.Transaction{}); err != nil {
		log.Printf("Warning: database auto-migration failed: %v\n", err)
	}

	atomicRepo := repository.NewAtomicRepository(db)
	walletRepo := repository.NewWalletRepository(db)
	transactionRepo := repository.NewTransactionRepository(db)

	walletUsecase := usecase.NewWalletUsecase(atomicRepo, walletRepo, transactionRepo)

	walletHandler := http_handler.NewWalletHandler(walletUsecase)

	router := http_server.NewRouter(walletHandler)

	addr := fmt.Sprintf(":%d", cfg.Service.ServicePort)
	srv := &http.Server{
		Addr:    addr,
		Handler: router,
	}

	go func() {
		log.Printf("Starting HTTP server on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start HTTP server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)

	signal.Notify(quit, os.Interrupt)

	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), cfg.Service.ServiceTimeout)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	sqlDB, err := db.DB()
	if err == nil {
		log.Println("Closing database connection pool...")
		sqlDB.Close()
	}

	log.Println("Server stopped gracefully")
}
