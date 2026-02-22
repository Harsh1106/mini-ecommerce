package controllers

import (
	"context"
	"encoding/json"
	"net/http"

	"mini-ecommerce-backend/entity"
	"mini-ecommerce-backend/services"

	"github.com/aws/aws-lambda-go/events"
)

// POST /cart
func AddToCart(
	ctx context.Context,
	req events.APIGatewayProxyRequest,
) (events.APIGatewayProxyResponse, error) {

	var item entity.CartItem

	// Parse request body
	err := json.Unmarshal([]byte(req.Body), &item)
	if err != nil {
		return events.APIGatewayProxyResponse{
			StatusCode: http.StatusBadRequest,
			Body:       "Invalid cart item",
		}, nil
	}

	// Call service layer
	if err := services.AddToCart(item); err != nil {
		return events.APIGatewayProxyResponse{
			StatusCode: http.StatusBadRequest,
			Body:       err.Error(),
		}, nil
	}

	// Success response
	responseBody, _ := json.Marshal(map[string]string{
		"message": "Item added to cart",
	})

	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusOK,
		Body:       string(responseBody),
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
	}, nil
}