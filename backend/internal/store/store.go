package store

import (
	"inventory-app/internal/model"
	"sync"
)

type Store struct {
	data map[string]model.Product
	mu   sync.Mutex
}

// NewStore iniializes and return new Store
func NewStore() *Store {
	return &Store{
		data: make(map[string]model.Product),
	}
}

// Create adds a new product to the store
func (s *Store) Create(p model.Product) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data[p.ID] = p
}

// Get all product
func (s *Store) GetAll() []model.Product {
	s.mu.Lock()
	defer s.mu.Unlock()

	products := make([]model.Product, 0, len(s.data))
	for _, p := range s.data {
		products = append(products, p)
	}
	return products
}

// Delete product by ID
func (s *Store) Delete(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.data, id)
}

// Update Product
func (s *Store) Update(id string, p model.Product) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, exists := s.data[id]
	if !exists {
		return false
	}
	s.data[id] = p
	return true
}
