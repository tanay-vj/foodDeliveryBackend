package services

import (
	"fmt"
	"polarisR2/models"
	"polarisR2/repository"
	"strings"
)

type RiderService struct {
	store   *repository.MemoryStore
	counter int
}

func NewRiderService(memoryStore *repository.MemoryStore) *RiderService {
	return &RiderService{store: memoryStore, counter: 0}
}

func (s *RiderService) RegisterRider(name, phone, vehicleNo string, lat, lon float64) (*models.Rider, error) {
	s.counter++
	cleanName := strings.ToLower(strings.ReplaceAll(name, " ", "_"))

	rider := &models.Rider{
		ID:        fmt.Sprintf("rider_%s_%d", cleanName, s.counter),
		Name:      name,
		Phone:     phone,
		VehicleNo: vehicleNo,
		Latitude:  lat,
		Longitude: lon,
		Available: true,
	}

	if err := s.store.CreateRider(rider); err != nil {
		return nil, err
	}
	return rider, nil
}

func (s *RiderService) GetRider(id string) (*models.Rider, error) {
	return s.store.GetRider(id)
}

func (s *RiderService) UpdateLocation(id string, lat, lon float64) error {
	return s.store.UpdateRiderLocation(id, lat, lon)
}

func (s *RiderService) FindAvailableRider(lat, lon float64) (*models.Rider, error) {
	riders := s.store.GetAvailableRiders()
	if len(riders) == 0 {
		return nil, repository.ErrNotFound
	}
	return riders[0], nil
}
