package services

import (
	"mini-ecommerce-backend/entity"
	"mini-ecommerce-backend/repositories"
)

// Checkout flow
func Checkout() entity.CheckoutResponse {
	repositories.ClearCart()

	return entity.CheckoutResponse{
		Status:  "SUCCESS",
		OrderID: "ORDER-12345",
	}
}