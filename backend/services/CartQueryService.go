package services

import (
	"mini-ecommerce-backend/entity"
	"mini-ecommerce-backend/repositories"
)

// Cart read operations
func GetCart() []entity.CartItem {
	return repositories.GetCart()
}