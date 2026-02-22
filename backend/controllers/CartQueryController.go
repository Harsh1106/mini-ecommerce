package controllers

import (
	"context"
	"encoding/json"
	"net/http"

	"mini-ecommerce-backend/services"

	"github.com/aws/aws-lambda-go/events"
)

// GET /cart
func GetCart(
	ctx context.Context,
	req events.APIGatewayProxyRequest,
) (events.APIGatewayProxyResponse, error) {

	cart := services.GetCart()

	body, _ := json.Marshal(cart)

	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusOK,
		Body:       string(body),
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
	}, nil
}