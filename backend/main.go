package main

import (
	"context"
	"net/http"

	"mini-ecommerce-backend/controllers"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
)

func router(
	ctx context.Context,
	req events.APIGatewayProxyRequest,
) (events.APIGatewayProxyResponse, error) {

	// CORS
	if req.HTTPMethod == http.MethodOptions {
		return events.APIGatewayProxyResponse{
			StatusCode: http.StatusOK,
			Headers: corsHeaders(),
		}, nil
	}

	var res events.APIGatewayProxyResponse
	var err error

	switch {
	case req.Path == "/products" && req.HTTPMethod == http.MethodGet:
		res, err = controllers.GetProducts(ctx, req)

	case req.Path == "/cart" && req.HTTPMethod == http.MethodGet:
		res, err = controllers.GetCart(ctx, req)

	case req.Path == "/cart" && req.HTTPMethod == http.MethodPost:
		res, err = controllers.AddToCart(ctx, req)

	case req.Path == "/checkout" && req.HTTPMethod == http.MethodPost:
		res, err = controllers.Checkout(ctx, req)

	default:
		res = events.APIGatewayProxyResponse{
			StatusCode: http.StatusNotFound,
			Body:       "Route not found",
		}
	}

	// Attaching CORS headers to every response
	res.Headers = corsHeaders()
	return res, err
}

func corsHeaders() map[string]string {
	return map[string]string{
		"Access-Control-Allow-Origin":  "*",
		"Access-Control-Allow-Methods": "GET,POST,OPTIONS",
		"Access-Control-Allow-Headers": "Content-Type",
	}
}

func main() {
	lambda.Start(router)
}