
package handler

import (
    "errors"
    "encoding/json"
    "net/http"

    "distributed-order-processing/internal/order"
    "distributed-order-processing/internal/order/service"

    "github.com/google/uuid"
)

type OrderHandler struct {
	Service *service.OrderService
}

func NewOrderHandler(svc *service.OrderService) *OrderHandler {
	return &OrderHandler{
		Service: svc,
	}
}

func (h *OrderHandler) CreateOrder(
	w http.ResponseWriter,
	r *http.Request,
) {
	var req order.CreateOrderRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	result, err := h.Service.CreateOrder(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(result)
}

func (h *OrderHandler) GetOrder(
    w http.ResponseWriter,
    r *http.Request,
) {
    id, err := uuid.Parse(r.PathValue("id"))
    if err != nil {
        http.Error(
            w,
            "Invalid order ID",
            http.StatusBadRequest,
        )
        return
    }

    result, err := h.Service.GetOrder(r.Context(), id)
    if err != nil {
        if errors.Is(err, order.ErrOrderNotFound) {
            http.Error(
                w,
                "Order not found",
                http.StatusNotFound,
            )
            return
        }

        http.Error(
            w,
            "Internal server error",
            http.StatusInternalServerError,
        )
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)

    json.NewEncoder(w).Encode(result)
}

func (h *OrderHandler) ListOrders(w http.ResponseWriter, r *http.Request) {
	results, err := h.Service.ListOrders(r.Context())
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(results)
}
