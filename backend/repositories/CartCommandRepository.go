package repositories

import "mini-ecommerce-backend/entity"

// Cart write operations
func AddToCart(item entity.CartItem) {
	cart = append(cart, item)
}

func ClearCart() {
	cart = []entity.CartItem{}
}