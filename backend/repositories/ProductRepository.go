package repositories

import "mini-ecommerce-backend/entity"

// In-memory product storage
var products = []entity.Product{
	{ID: 1, Name: "Laptop", Price: 50000},
	{ID: 2, Name: "Phone", Price: 20000},
	{ID: 3, Name: "Headphones", Price: 3000},
}

// Product read operations
func GetAllProducts() []entity.Product {
	return products
}