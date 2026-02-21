package controllers

import (
	"encoding/json"
	"net/http"

	"mini-ecommerce-backend/services"
)

// GET /cart
func GetCart(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(services.GetCart())
}