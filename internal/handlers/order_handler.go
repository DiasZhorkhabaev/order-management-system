package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"order-management-system/internal/logger"
	"order-management-system/internal/models"
	"order-management-system/internal/service"
	"order-management-system/internal/worker"
)

type OrderHandler struct {
	orderService *service.OrderService
	orderWorker  *worker.OrderWorker
}

func NewOrderHandler(
	orderService *service.OrderService,
	orderWorker *worker.OrderWorker,
) *OrderHandler {

	return &OrderHandler{
		orderService: orderService,
		orderWorker:  orderWorker,
	}
}

func (h *OrderHandler) Create(
	w http.ResponseWriter,
	r *http.Request,
) {

	var order models.Order

	err := json.NewDecoder(
		r.Body,
	).Decode(&order)

	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusBadRequest,
		)
		return
	}

	err = h.orderService.Create(&order)

	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusInternalServerError,
		)
		return
	}

	h.orderWorker.OrderChannel <- order

	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(
		map[string]string{
			"message": "order created",
		},
	)

	logger.Log.Println(
		"Order created:",
		order.CustomerName,
		order.ProductName,
	)
}

func (h *OrderHandler) GetAll(
	w http.ResponseWriter,
	r *http.Request,
) {

	orders, err := h.orderService.GetAll()

	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusInternalServerError,
		)
		return
	}

	json.NewEncoder(w).Encode(orders)
}

func (h *OrderHandler) GetByID(
	w http.ResponseWriter,
	r *http.Request,
) {

	idStr := strings.TrimPrefix(
		r.URL.Path,
		"/orders/",
	)

	id, err := strconv.Atoi(idStr)

	if err != nil {
		http.Error(
			w,
			"invalid id",
			http.StatusBadRequest,
		)
		return
	}

	order, err := h.orderService.GetByID(id)

	if err != nil {
		http.Error(
			w,
			"order not found",
			http.StatusNotFound,
		)
		return
	}

	json.NewEncoder(w).Encode(order)
}

type UpdateStatusRequest struct {
	Status string `json:"status"`
}

func (h *OrderHandler) UpdateStatus(
	w http.ResponseWriter,
	r *http.Request,
) {

	path := strings.TrimPrefix(
		r.URL.Path,
		"/orders/",
	)

	parts := strings.Split(path, "/")

	idStr := parts[0]

	id, err := strconv.Atoi(idStr)

	if err != nil {
		http.Error(
			w,
			"invalid id",
			http.StatusBadRequest,
		)
		return
	}

	var req UpdateStatusRequest

	err = json.NewDecoder(
		r.Body,
	).Decode(&req)

	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusBadRequest,
		)
		return
	}

	err = h.orderService.UpdateStatus(
		id,
		req.Status,
	)

	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusInternalServerError,
		)
		return
	}

	json.NewEncoder(w).Encode(
		map[string]string{
			"message": "status updated",
		},
	)

	logger.Log.Println(
		"Order status updated:",
		id,
		req.Status,
	)
}

func (h *OrderHandler) Delete(
	w http.ResponseWriter,
	r *http.Request,
) {

	idStr := strings.TrimPrefix(
		r.URL.Path,
		"/orders/",
	)

	id, err := strconv.Atoi(idStr)

	if err != nil {
		http.Error(
			w,
			"invalid id",
			http.StatusBadRequest,
		)
		return
	}

	err = h.orderService.Delete(id)

	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusInternalServerError,
		)
		return
	}

	json.NewEncoder(w).Encode(
		map[string]string{
			"message": "order deleted",
		},
	)
}
