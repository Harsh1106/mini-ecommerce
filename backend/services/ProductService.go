package services

import (
	"mini-ecommerce-backend/entity"
	"mini-ecommerce-backend/repositories"
)

// Product-related business logic
func GetProducts() []entity.Product {
	return repositories.GetAllProducts()
}