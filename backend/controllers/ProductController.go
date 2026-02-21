package controllers

import (
	"encoding/json"
	"net/http"

	"mini-ecommerce-backend/entity"
	"mini-ecommerce-backend/services"
)

// GET /products
func GetProducts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(services.GetProducts())
}

// GET /cart
func GetCart(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(services.GetCart())
}

// POST /cart
func AddToCart(w http.ResponseWriter, r *http.Request) {
	var item entity.CartItem

	err := json.NewDecoder(r.Body).Decode(&item)
	if err != nil {
		http.Error(w, "Invalid cart item", http.StatusBadRequest)
		return
	}

	if err := services.AddToCart(item); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Item added to cart",
	})
}

// POST /checkout
func Checkout(w http.ResponseWriter, r *http.Request) {
	response := services.Checkout()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
