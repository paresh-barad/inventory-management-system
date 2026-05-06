package handler

import (
	"context"
	"encoding/json"
	"inventory-app/internal/service"
	"strings"

	"github.com/aws/aws-lambda-go/events"
)

type Handler struct {
	service *service.Service
}

func NewHandler(s *service.Service) *Handler {
	return &Handler{service: s}
}

// Entry point
func (h *Handler) Handle(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	return h.route(req)
}

func (h *Handler) route(req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	switch {
	// GET product
	case req.HTTPMethod == "GET" && req.Path == "/products":
		return h.getProducts(req)

	// POST /products
	case req.HTTPMethod == "POST" && req.Path == "/products":
		return h.createProduct(req)

	// DELETE /products/{id}
	case req.HTTPMethod == "DELETE" && strings.HasPrefix(req.Path, "/products/"):
		return h.deleteProduct(req)

	// PUT /products/{id}
	case req.HTTPMethod == "PUT" && strings.HasPrefix(req.Path, "/products/"):
		return h.updateProduct(req)

	default:
		return buildResponse(404, map[string]string{"error": "Not Found"})
	}
}

func (h *Handler) createProduct(req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	var body struct {
		Name     string `json:"name"`
		Quantity int    `json:"quantity"`
	}

	if err := json.Unmarshal([]byte(req.Body), &body); err != nil {
		return buildResponse(400, map[string]string{"error": "Invalid request body"})
	}

	if body.Name == "" {
		return buildResponse(400, map[string]string{"error": "Name is required"})
	}

	product := h.service.CreateProduct(body.Name, body.Quantity)

	return buildResponse(201, product)
}

func (h *Handler) getProducts(req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {

	name := req.QueryStringParameters["name"]
	sortBy := req.QueryStringParameters["sort"]

	products := h.service.GetProductsWithFilter(name, sortBy)
	return buildResponse(200, products)
}

func (h *Handler) deleteProduct(req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	parts := strings.Split(req.Path, "/")
	if len(parts) > 3 {
		return buildResponse(400, map[string]string{"error": "InvalidID"})
	}

	id := parts[2]
	h.service.DeleteProduct(id)
	return buildResponse(200, map[string]string{"message": "Deleted"})
}

func (h *Handler) updateProduct(req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	parts := strings.Split(req.Path, "/")

	if len(parts) > 3 {
		return buildResponse(400, map[string]string{
			"error": "Invalid ID",
		})
	}

	id := parts[2]

	var body struct {
		Name     string `json:"name"`
		Quantity int    `json:"quantity"`
	}

	if err := json.Unmarshal([]byte(req.Body), &body); err != nil {
		return buildResponse(400, map[string]string{
			"error": "Invalid request body",
		})
	}

	if body.Name == "" {
		return buildResponse(400, map[string]string{
			"error": "Name is required",
		})
	}

	product, updated := h.service.UpdateProduct(
		id,
		body.Name,
		body.Quantity,
	)

	if !updated {
		return buildResponse(404, map[string]string{
			"error": "Product not found",
		})
	}

	return buildResponse(200, product)

}

func buildResponse(status int, body interface{}) (events.APIGatewayProxyResponse, error) {
	jsonBody, _ := json.Marshal((body))
	return events.APIGatewayProxyResponse{
		StatusCode: status,
		Body:       string(jsonBody),
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
	}, nil
}
