package main

import (
	"log"
	"net/http"

	"distributed-order-processing/internal/database"
)

func main() {
	db, err := database.NewPostgresConnection()
	if err != nil {
		log.Fatal("Database connection failed:", err)
	}
	defer db.Close()

	log.Println("PostgreSQL connected successfully!")

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	log.Println("Order API listening on :8080")

	log.Fatal(http.ListenAndServe(":8080", mux))
}