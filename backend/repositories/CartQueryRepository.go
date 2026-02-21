package repositories

import "mini-ecommerce-backend/entity"

// In-memory cart storage
var cart []entity.CartItem

// Cart read operations
func GetCart() []entity.CartItem {
	return cart
}