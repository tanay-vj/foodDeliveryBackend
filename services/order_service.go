package services

import (
	"errors"
	"fmt"
	"polarisR2/models"
	"polarisR2/repository"
	"time"
)

var (
	ErrInvalidOrder       = errors.New("invalid order: no items")
	ErrInvalidCoupon      = errors.New("invalid or expired coupon")
	ErrRestaurantNotFound = errors.New("restaurant not found")
	ErrMenuItemNotFound   = errors.New("menu item not found")
)

type OrderService struct {
	store             *repository.MemoryStore
	riderService      *RiderService
	restaurantService *RestaurantService
	counter           int
}

func NewOrderService(memoryStore *repository.MemoryStore, riderService *RiderService, restaurantService *RestaurantService) *OrderService {
	return &OrderService{
		store:             memoryStore,
		riderService:      riderService,
		restaurantService: restaurantService,
		counter:           0,
	}
}

func (s *OrderService) PlaceOrder(userID, restaurantID string, items []models.OrderItem, couponCode string) (*models.Order, error) {
	if len(items) == 0 {
		return nil, ErrInvalidOrder
	}

	restaurant, err := s.restaurantService.GetRestaurant(restaurantID)
	if err != nil {
		return nil, ErrRestaurantNotFound
	}

	totalAmount := 0.0
	for i := range items {
		menuItem, err := s.findMenuItem(restaurant.Menu, items[i].MenuItemID)
		if err != nil {
			return nil, ErrMenuItemNotFound
		}
		items[i].Price = menuItem.Price
		items[i].Name = menuItem.Name
		totalAmount += menuItem.Price * float64(items[i].Quantity)
	}

	discount := 0.0
	if couponCode != "" {
		discount, err = s.applyCoupon(couponCode, totalAmount)
		if err != nil {
			return nil, err
		}
	}

	finalAmount := totalAmount - discount
	s.counter++

	order := &models.Order{
		ID:           fmt.Sprintf("order_%d", s.counter),
		UserID:       userID,
		RestaurantID: restaurantID,
		Items:        items,
		TotalAmount:  totalAmount,
		Discount:     discount,
		FinalAmount:  finalAmount,
		Status:       models.OrderPlaced,
		CouponCode:   couponCode,
		CreatedAt:    time.Now(),
	}

	if err = s.store.CreateOrder(order); err != nil {
		return nil, err
	}

	rider, err := s.riderService.FindAvailableRider(restaurant.Latitude, restaurant.Longitude)
	if err == nil {
		s.store.AssignRiderToOrder(order.ID, rider.ID)
		s.store.UpdateRiderAvailability(rider.ID, false)
		order.RiderID = rider.ID
	}

	return order, nil
}

func (s *OrderService) findMenuItem(menu []models.MenuItem, itemID string) (*models.MenuItem, error) {
	for i := range menu {
		if menu[i].ID == itemID {
			return &menu[i], nil
		}
	}
	return nil, ErrMenuItemNotFound
}

func (s *OrderService) applyCoupon(code string, orderAmount float64) (float64, error) {
	coupon, err := s.store.GetCoupon(code)
	if err != nil {
		return 0, ErrInvalidCoupon
	}

	discount := orderAmount * (coupon.DiscountPercent / 100.0)
	if discount > coupon.MaxDiscount {
		discount = coupon.MaxDiscount
	}

	return discount, nil
}

func (s *OrderService) GetOrder(id string) (*models.Order, error) {
	return s.store.GetOrder(id)
}

func (s *OrderService) GetUserOrderHistory(userID string) []*models.Order {
	return s.store.GetOrdersByUser(userID)
}

func (s *OrderService) GetRiderOrderHistory(riderID string) []*models.Order {
	return s.store.GetOrdersByRider(riderID)
}

func (s *OrderService) MarkOrderDelivered(orderID, riderID string) error {
	order, err := s.store.GetOrder(orderID)
	if err != nil {
		return err
	}

	if order.RiderID != riderID {
		return errors.New("rider not assigned to this order")
	}

	order.Status = models.OrderDelivered
	s.store.UpdateRiderAvailability(riderID, true)
	return nil
}

func (s *OrderService) CreateCoupon(code string, discountPercent, maxDiscount float64) (*models.Coupon, error) {
	coupon := &models.Coupon{
		Code:            code,
		DiscountPercent: discountPercent,
		MaxDiscount:     maxDiscount,
	}

	if err := s.store.CreateCoupon(coupon); err != nil {
		return nil, err
	}
	return coupon, nil
}
