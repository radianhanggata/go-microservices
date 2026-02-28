package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"rmah/resource-server/internal/resource"
)

func main() {
	cfg, err := resource.LoadConfig()
	if err != nil {
		log.Fatal("Config error: ", err)
	}

	publicKey, err := resource.LoadKeys(cfg)
	if err != nil {
		log.Fatal("Load keys error: ", err)
	}

	db, err := resource.InitDB(cfg.DBDSN)
	if err != nil {
		log.Fatal("DB error: ", err)
	}

	service := resource.NewService(db)
	handler := resource.NewHandler(service)

	mux := http.NewServeMux()
	mux.Handle("/me", resource.Middleware(http.HandlerFunc(handler.MeHandler), publicKey))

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
