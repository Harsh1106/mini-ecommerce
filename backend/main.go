package main

import (
	"log"
	"net/http"

	"mini-ecommerce-backend/controllers"
)

func main() {
	http.HandleFunc("/products", controllers.GetProducts)

	http.HandleFunc("/cart", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			controllers.GetCart(w, r)
		} else if r.Method == http.MethodPost {
			controllers.AddToCart(w, r)
		}
	})

	http.HandleFunc("/checkout", controllers.Checkout)

	log.Println("Server started at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
