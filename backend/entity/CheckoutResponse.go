package entity

type CheckoutResponse struct {
	Status  string `json:"status"`
	OrderID string `json:"orderId"`
}