package controllers

import (
	"context"
	"encoding/json"
	"net/http"

	"mini-ecommerce-backend/services"

	"github.com/aws/aws-lambda-go/events"
)

// POST /checkout
func Checkout(
	ctx context.Context,
	req events.APIGatewayProxyRequest,
) (events.APIGatewayProxyResponse, error) {

	response := services.Checkout()

	body, _ := json.Marshal(response)

	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
	}, nil
}