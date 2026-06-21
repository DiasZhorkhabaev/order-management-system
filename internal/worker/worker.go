package worker

import (
	"log"
	"time"

	"order-management-system/internal/models"
)

type OrderWorker struct {
	OrderChannel chan models.Order
	WorkerCount  int
}

func NewOrderWorker() *OrderWorker {

	return &OrderWorker{
		OrderChannel: make(chan models.Order),
		WorkerCount:  3,
	}
}

func (w *OrderWorker) Start() {

	for i := 1; i <= w.WorkerCount; i++ {

		workerID := i

		go func() {

			for order := range w.OrderChannel {

				log.Printf(
					"Worker %d received order %d",
					workerID,
					order.ID,
				)

				time.Sleep(3 * time.Second)

				log.Printf(
					"Worker %d processed order %d",
					workerID,
					order.ID,
				)
			}
		}()
	}
}
