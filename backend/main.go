package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"appdirect-ai-workshop/api"
	"appdirect-ai-workshop/config"
	"appdirect-ai-workshop/services"

	"github.com/gorilla/mux"
)

func main() {
	// Load configuration
	if err := config.Load(); err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize Firebase
	ctx := context.Background()
	if err := services.InitializeFirebase(ctx); err != nil {
		log.Fatalf("Failed to initialize Firebase: %v", err)
	}
	defer services.CloseFirebase()

	// Setup router
	router := mux.NewRouter()

	// Apply CORS middleware to all routes
	router.Use(api.CORS)

	// Public routes
	public := router.PathPrefix("/api").Subrouter()
	public.HandleFunc("/attendees", api.RegisterAttendee).Methods("POST", "OPTIONS")
	public.HandleFunc("/attendees/count", api.GetAttendeeCount).Methods("GET", "OPTIONS")
	public.HandleFunc("/speakers", api.GetSpeakers).Methods("GET", "OPTIONS")
	public.HandleFunc("/sessions", api.GetSessions).Methods("GET", "OPTIONS")

	// Admin routes (require authentication)
	admin := router.PathPrefix("/api").Subrouter()
	admin.Use(api.AdminAuth)
	admin.HandleFunc("/attendees", api.GetAttendees).Methods("GET", "OPTIONS")
	admin.HandleFunc("/attendees", api.DeleteAttendee).Methods("DELETE", "OPTIONS")
	admin.HandleFunc("/attendees/stats", api.GetAttendeeStats).Methods("GET", "OPTIONS")
	admin.HandleFunc("/speakers", api.CreateSpeaker).Methods("POST", "OPTIONS")
	admin.HandleFunc("/speakers", api.UpdateSpeaker).Methods("PUT", "OPTIONS")
	admin.HandleFunc("/speakers", api.DeleteSpeaker).Methods("DELETE", "OPTIONS")
	admin.HandleFunc("/sessions", api.CreateSession).Methods("POST", "OPTIONS")
	admin.HandleFunc("/sessions", api.UpdateSession).Methods("PUT", "OPTIONS")
	admin.HandleFunc("/sessions", api.DeleteSession).Methods("DELETE", "OPTIONS")

	// Admin auth route (public)
	public.HandleFunc("/admin/auth", api.AdminAuthHandler).Methods("POST", "OPTIONS")

	// Health check
	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}).Methods("GET")

	// Start server
	port := config.AppConfig.Port
	server := &http.Server{
		Addr:         ":" + port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	go func() {
		log.Printf("Server starting on port %s", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}

