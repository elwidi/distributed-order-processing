
package main

import (
	"log"
	"net/http"

	"distributed-order-processing/internal/database"
	"distributed-order-processing/internal/order/handler"
	"distributed-order-processing/internal/order/repository"
	"distributed-order-processing/internal/order/service"
)

func main() {
	db, err := database.NewPostgresConnection()
	if err != nil {
		log.Fatal("Database connection failed:", err)
	}
	defer db.Close()

	log.Println("PostgreSQL connected successfully!")

	orderRepo := repository.NewOrderRepository(db)
	orderService := service.NewOrderService(orderRepo)
	orderHandler := handler.NewOrderHandler(orderService)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"alive"}`))
	})

	mux.HandleFunc("GET /ready", func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		if err := db.Ping(r.Context()); err != nil {
			http.Error(w, `{"status":"not_ready"}`, http.StatusServiceUnavailable)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ready"}`))
	})

	mux.HandleFunc("POST /orders", orderHandler.CreateOrder)
	mux.HandleFunc("GET /orders", orderHandler.ListOrders)

	mux.HandleFunc("GET /orders/{id}", orderHandler.GetOrder)


	mux.HandleFunc(
		"PATCH /orders/{id}/cancel",
		orderHandler.CancelOrder,
	)

	log.Println("Order API listening on :8080")

	log.Fatal(http.ListenAndServe(":8080", mux))
}
