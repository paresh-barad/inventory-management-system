package main

import (
	"context"
	"fmt"
	"inventory-app/internal/handler"
	"inventory-app/internal/service"
	"inventory-app/internal/store"
	"io"
	"log"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
)

func main() {
	// 1. Initialize store
	store := store.NewStore()

	// 2. Initialize service
	service := service.NewService(store)

	// 3. Initialize Handler
	h := handler.NewHandler(service)

	// 4. Start http server
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {

		// CORS Headers
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS, PUT")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		// Handle preflight request
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		// Read body
		body, _ := io.ReadAll(r.Body)

		//mapping query params
		queryParams := map[string]string{}
		for key, values := range r.URL.Query() {
			if len(values) > 0 {
				queryParams[key] = values[0]
			}
		}

		// convert http req to lambda req
		req := events.APIGatewayProxyRequest{
			HTTPMethod:            r.Method,
			Path:                  r.URL.Path,
			Body:                  string(body),
			QueryStringParameters: queryParams,
		}

		// call lambda handler
		resp, _ := h.Handle(context.Background(), req)

		//write response
		for k, v := range resp.Headers {
			w.Header().Set(k, v)
		}

		w.WriteHeader(resp.StatusCode)
		fmt.Fprint(w, resp.Body)
	})

	fmt.Println("Server running on http://localhost:8080")

	log.Fatal(http.ListenAndServe(":8080", nil))
}
