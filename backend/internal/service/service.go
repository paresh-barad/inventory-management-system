package service

import (
	"inventory-app/internal/model"
	"inventory-app/internal/store"
	"sort"
	"strings"

	"github.com/google/uuid"
)

type Service struct {
	store *store.Store
}

// constructor
func NewService(s *store.Store) *Service {
	return &Service{store: s}
}

// Create Product
func (s *Service) CreateProduct(name string, quantity int) model.Product {
	product := model.Product{
		ID:       uuid.New().String(),
		Name:     name,
		Quantity: quantity,
	}
	s.store.Create(product)
	return product
}

// Delete Product
func (s *Service) DeleteProduct(id string) {
	s.store.Delete(id)
}

// Get products with filter
func (s *Service) GetProductsWithFilter(name string, sortBy string) []model.Product {

	products := s.store.GetAll()

	//filter by name
	if name != "" {
		filtered := []model.Product{}
		for _, p := range products {
			if strings.Contains(strings.ToLower(p.Name), strings.ToLower(name)) {
				filtered = append(filtered, p)
			}
		}
		products = filtered
	}

	//sort by quentity
	if sortBy == "quantity" {
		sort.Slice(products, func(i, j int) bool {
			return products[i].Quantity < products[j].Quantity
		})
	}

	return products
}

// Update Product
func (s *Service) UpdateProduct(id string, name string, quantity int) (model.Product, bool) {
	product := model.Product{
		ID:       id,
		Name:     name,
		Quantity: quantity,
	}

	updated := s.store.Update(id, product)

	return product, updated
}
