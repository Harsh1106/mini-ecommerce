package controllers

import (
	"encoding/json"
	"net/http"

	"mini-ecommerce-backend/services"
)

// POST /checkout
func Checkout(w http.ResponseWriter, r *http.Request) {
	response := services.Checkout()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}