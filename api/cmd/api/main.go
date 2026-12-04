package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"github.com/imrishabk/monitorz/api/internal/config"
	"github.com/imrishabk/monitorz/api/internal/db"
	"github.com/joho/godotenv"
)

func init() {
	if err := godotenv.Load(); err != nil {
		panic("Failed to load environment variable")
	}
}

func main() {
	connStr := config.GetDatabaseURL()
	pool, err := db.Connect(context.Background(), connStr)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer pool.Close()
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		var one int
		if err := pool.QueryRow(r.Context(), "SELECT 1").Scan(&one); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			if err := json.NewEncoder(w).Encode(`{"status": 500", "error": "failed to contact server", message: "database error"}`); err != nil {
				log.Printf("failed to write response: %v", err)
			}
		}
	})
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("failed to start http server: %v", err)
	}
}
