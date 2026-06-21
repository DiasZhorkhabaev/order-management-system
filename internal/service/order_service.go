package service

import (
	"order-management-system/internal/models"
	"order-management-system/internal/repository"
)

type OrderService struct {
	orderRepo *repository.OrderRepository
}

func NewOrderService(
	orderRepo *repository.OrderRepository,
) *OrderService {

	return &OrderService{
		orderRepo: orderRepo,
	}
}

func (s *OrderService) Create(
	order *models.Order,
) error {

	order.Status = "NEW"

	return s.orderRepo.Create(order)
}

func (s *OrderService) GetAll() (
	[]models.Order,
	error,
) {

	return s.orderRepo.GetAll()
}

func (s *OrderService) GetByID(id int) (*models.Order, error) {

	return s.orderRepo.GetByID(id)
}

func (s *OrderService) UpdateStatus(
	id int,
	status string,
) error {

	return s.orderRepo.UpdateStatus(
		id,
		status,
	)
}

func (s *OrderService) Delete(
	id int,
) error {

	return s.orderRepo.Delete(id)
}
