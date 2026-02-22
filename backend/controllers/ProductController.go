package controllers

import (
	"context"
	"encoding/json"
	"net/http"

	"mini-ecommerce-backend/services"

	"github.com/aws/aws-lambda-go/events"
)

// GET /products
func GetProducts(
	ctx context.Context,
	req events.APIGatewayProxyRequest,
) (events.APIGatewayProxyResponse, error) {

	products := services.GetProducts()

	body, _ := json.Marshal(products)

	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
	}, nil
}