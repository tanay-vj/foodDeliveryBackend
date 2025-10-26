package services

import (
	"fmt"
	"polarisR2/models"
	"polarisR2/repository"
	"strings"
)

type UserService struct {
	store   *repository.MemoryStore
	counter int
}

func NewUserService(memoryStore *repository.MemoryStore) *UserService {
	return &UserService{store: memoryStore, counter: 0}
}

func (s *UserService) RegisterUser(name, phone, address string) (*models.User, error) {
	s.counter++
	cleanName := strings.ToLower(strings.ReplaceAll(name, " ", "_"))

	user := &models.User{
		ID:      fmt.Sprintf("user_%s_%d", cleanName, s.counter),
		Name:    name,
		Phone:   phone,
		Address: address,
	}

	//Call repository to store it
	if err := s.store.CreateUser(user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) GetUser(id string) (*models.User, error) {
	return s.store.GetUser(id)
}

func (s *UserService) GetAllUsers() []*models.User {
	return s.store.GetAllUsers()
}
