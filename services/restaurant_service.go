package services

import (
	"fmt"
	"polarisR2/models"
	"polarisR2/repository"
	"strings"
)

type RestaurantService struct {
	store       *repository.MemoryStore
	counter     int
	itemCounter int
}

func NewRestaurantService(memoryStore *repository.MemoryStore) *RestaurantService {
	return &RestaurantService{store: memoryStore, counter: 0, itemCounter: 0}
}

func (s *RestaurantService) RegisterRestaurant(name, address string, lat, lon float64) (*models.Restaurant, error) {
	s.counter++
	cleanName := strings.ToLower(strings.ReplaceAll(name, " ", "_"))

	restaurant := &models.Restaurant{
		ID:        fmt.Sprintf("restaurant_%s_%d", cleanName, s.counter),
		Name:      name,
		Address:   address,
		Latitude:  lat,
		Longitude: lon,
		Menu:      []models.MenuItem{},
	}

	if err := s.store.CreateRestaurant(restaurant); err != nil {
		return nil, err
	}
	return restaurant, nil
}

func (s *RestaurantService) GetRestaurant(id string) (*models.Restaurant, error) {
	return s.store.GetRestaurant(id)
}

func (s *RestaurantService) GetAllRestaurants() []*models.Restaurant {
	return s.store.GetAllRestaurants()
}

func (s *RestaurantService) AddMenuItems(restaurantID string, items []models.MenuItem) error {
	for i := range items {
		s.itemCounter++
		cleanName := strings.ToLower(strings.ReplaceAll(items[i].Name, " ", "_"))
		items[i].ID = fmt.Sprintf("item_%s_%d", cleanName, s.itemCounter)
		items[i].Available = true
	}
	return s.store.AddMenuItems(restaurantID, items)
}

func (s *RestaurantService) GetMenu(restaurantID string) ([]models.MenuItem, error) {
	restaurant, err := s.store.GetRestaurant(restaurantID)
	if err != nil {
		return nil, err
	}
	return restaurant.Menu, nil
}
