package models

import "time"

type OrderHistory struct {
	ID        int       `json:"id"`
	OrderID   int       `json:"order_id"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type UpdateOrderStatusRequest struct {
	Status string `json:"status"`
}
