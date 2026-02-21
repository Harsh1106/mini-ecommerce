package services

import (
	"errors"

	"mini-ecommerce-backend/entity"
	"mini-ecommerce-backend/repositories"
)

// Business validation error
var ErrInvalidQuantity = errors.New("invalid cart item")

// Cart write operations
func AddToCart(item entity.CartItem) error {
	if item.Quantity <= 0 {
		return ErrInvalidQuantity
	}
	repositories.AddToCart(item)
	return nil
}