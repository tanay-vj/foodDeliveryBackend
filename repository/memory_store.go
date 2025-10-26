package repository

import (
	"errors"
	"polarisR2/models"
	"sync"
)

var (
	ErrNotFound      = errors.New("entity not found")
	ErrAlreadyExists = errors.New("entity already exists")
)

// MemoryStore is an in-memory database for all entities
type MemoryStore struct {
	users       map[string]*models.User
	riders      map[string]*models.Rider
	restaurants map[string]*models.Restaurant
	orders      map[string]*models.Order
	coupons     map[string]*models.Coupon
	mu          sync.RWMutex
}

// NewMemoryStore creates a new in-memory store
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		users:       make(map[string]*models.User),
		riders:      make(map[string]*models.Rider),
		restaurants: make(map[string]*models.Restaurant),
		orders:      make(map[string]*models.Order),
		coupons:     make(map[string]*models.Coupon),
	}
}

// User operations
func (s *MemoryStore) CreateUser(user *models.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.users[user.ID]; exists {
		return ErrAlreadyExists
	}
	s.users[user.ID] = user
	return nil
}

func (s *MemoryStore) GetUser(id string) (*models.User, error) {
	user, exists := s.users[id]
	if !exists {
		return nil, ErrNotFound
	}
	return user, nil
}

func (s *MemoryStore) GetAllUsers() []*models.User {
	users := make([]*models.User, 0, len(s.users))
	for _, user := range s.users {
		users = append(users, user)
	}
	return users
}

// Rider operations
func (s *MemoryStore) CreateRider(rider *models.Rider) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.riders[rider.ID]; exists {
		return ErrAlreadyExists
	}
	s.riders[rider.ID] = rider
	return nil
}

func (s *MemoryStore) GetRider(id string) (*models.Rider, error) {
	rider, exists := s.riders[id]
	if !exists {
		return nil, ErrNotFound
	}
	return rider, nil
}

func (s *MemoryStore) UpdateRiderLocation(id string, lat, lon float64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	rider, exists := s.riders[id]
	if !exists {
		return ErrNotFound
	}
	rider.Latitude = lat
	rider.Longitude = lon
	return nil
}

func (s *MemoryStore) GetAvailableRiders() []*models.Rider {
	riders := make([]*models.Rider, 0)
	for _, rider := range s.riders {
		if rider.Available {
			riders = append(riders, rider)
		}
	}
	return riders
}

func (s *MemoryStore) UpdateRiderAvailability(id string, isAvailable bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	rider, exists := s.riders[id]
	if !exists {
		return ErrNotFound
	}
	rider.Available = isAvailable
	return nil
}

// Restaurant operations
func (s *MemoryStore) CreateRestaurant(restaurant *models.Restaurant) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.restaurants[restaurant.ID]; exists {
		return ErrAlreadyExists
	}
	s.restaurants[restaurant.ID] = restaurant
	return nil
}

func (s *MemoryStore) GetRestaurant(id string) (*models.Restaurant, error) {
	restaurant, exists := s.restaurants[id]
	if !exists {
		return nil, ErrNotFound
	}
	return restaurant, nil
}

func (s *MemoryStore) GetAllRestaurants() []*models.Restaurant {
	restaurants := make([]*models.Restaurant, 0, len(s.restaurants))
	for _, restaurant := range s.restaurants {
		restaurants = append(restaurants, restaurant)
	}
	return restaurants
}

func (s *MemoryStore) AddMenuItems(restaurantID string, items []models.MenuItem) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	restaurant, exists := s.restaurants[restaurantID]
	if !exists {
		return ErrNotFound
	}
	restaurant.Menu = append(restaurant.Menu, items...)
	return nil
}

// Order operations
func (s *MemoryStore) CreateOrder(order *models.Order) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.orders[order.ID]; exists {
		return ErrAlreadyExists
	}
	s.orders[order.ID] = order
	return nil
}

func (s *MemoryStore) GetOrder(id string) (*models.Order, error) {
	order, exists := s.orders[id]
	if !exists {
		return nil, ErrNotFound
	}
	return order, nil
}

func (s *MemoryStore) GetOrdersByUser(userID string) []*models.Order {
	orders := make([]*models.Order, 0)
	for _, order := range s.orders {
		if order.UserID == userID {
			orders = append(orders, order)
		}
	}
	return orders
}

func (s *MemoryStore) GetOrdersByRider(riderID string) []*models.Order {
	orders := make([]*models.Order, 0)
	for _, order := range s.orders {
		if order.RiderID == riderID && order.Status == models.OrderDelivered {
			orders = append(orders, order)
		}
	}
	return orders
}

func (s *MemoryStore) AssignRiderToOrder(orderID, riderID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	order, exists := s.orders[orderID]
	if !exists {
		return ErrNotFound
	}
	order.RiderID = riderID
	return nil
}

// Coupon operations (Bonus Feature)
func (s *MemoryStore) CreateCoupon(coupon *models.Coupon) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.coupons[coupon.Code]; exists {
		return ErrAlreadyExists
	}
	s.coupons[coupon.Code] = coupon
	return nil
}

func (s *MemoryStore) GetCoupon(code string) (*models.Coupon, error) {
	coupon, exists := s.coupons[code]
	if !exists {
		return nil, ErrNotFound
	}
	return coupon, nil
}
