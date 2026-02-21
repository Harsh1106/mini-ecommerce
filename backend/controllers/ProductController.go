package controllers

import (
	"encoding/json"
	"net/http"

	"mini-ecommerce-backend/services"
)

// GET /products
func GetProducts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(services.GetProducts())
}