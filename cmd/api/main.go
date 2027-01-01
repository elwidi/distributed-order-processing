
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"distributed-order-processing/internal/database"
	"distributed-order-processing/internal/messaging"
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

	brokers := strings.Split(os.Getenv("KAFKA_BROKERS"), ",")
	for i := range brokers {
		brokers[i] = strings.TrimSpace(brokers[i])
	}
	topic := os.Getenv("KAFKA_TOPIC")
	kafkaProducer, err := messaging.NewKafkaProducer(brokers, topic)
	if err != nil {
		log.Fatal("Kafka producer initialization failed:", err)
	}
	defer kafkaProducer.Close()
	log.Println("Kafka producer initialized")

	orderRepo := repository.NewOrderRepository(db)
	orderService := service.NewOrderService(orderRepo, kafkaProducer)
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

	server := &http.Server{Addr: ":8080", Handler: mux}
	stop, stopSignal := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignal()

	serverErr := make(chan error, 1)
	go func() {
		log.Println("Order API listening on :8080")
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("HTTP server failed:", err)
		}
	case <-stop.Done():
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			log.Println("HTTP server shutdown failed:", err)
		}
	}
}
