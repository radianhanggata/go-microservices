package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"rmah/auth-server/internal/auth"
)

func main() {
	cfg, err := auth.LoadConfig()
	if err != nil {
		log.Fatal("Config error: ", err)
	}

	privateKey, err := auth.LoadKeys(cfg)
	if err != nil {
		log.Fatal("Load keys error: ", err)
	}

	db, err := auth.InitDB(cfg.DBDSN)
	if err != nil {
		log.Fatal("DB error: ", err)
	}
	defer db.Close()

	if err = auth.Seed(db); err != nil {
		log.Fatal("Seed admin error: ", err)
	}

	service := auth.NewService(db, privateKey)
	handler := auth.NewHandler(service)

	mux := http.NewServeMux()
	mux.HandleFunc("/health", handler.HealthCheck)
	mux.HandleFunc("/login", handler.Login)

	server := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: mux,
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		log.Println("Server running on port " + cfg.AppPort)
		if err := server.ListenAndServeTLS(cfg.TLSCertFile, cfg.TLSKeyFile); err != nil && err != http.ErrServerClosed {
			log.Fatalf("ListenAndServeTLS error: %v", err)
		}
	}()

	<-stop
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err = server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited successfully")
}
