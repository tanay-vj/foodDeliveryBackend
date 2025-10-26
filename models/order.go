package models

import "time"

type OrderStatus string

const (
	OrderPlaced    OrderStatus = "PLACED"
	OrderDelivered OrderStatus = "DELIVERED"
)

type Order struct {
	ID           string      `json:"id"`
	UserID       string      `json:"user_id"`
	RestaurantID string      `json:"restaurant_id"`
	RiderID      string      `json:"rider_id,omitempty"`
	Items        []OrderItem `json:"items"`
	TotalAmount  float64     `json:"total_amount"`
	Discount     float64     `json:"discount"`
	FinalAmount  float64     `json:"final_amount"`
	Status       OrderStatus `json:"status"`
	CouponCode   string      `json:"coupon_code,omitempty"`
	CreatedAt    time.Time   `json:"created_at"`
}

type OrderItem struct {
	MenuItemID string  `json:"menu_item_id"`
	Name       string  `json:"name"`
	Quantity   int     `json:"quantity"`
	Price      float64 `json:"price"`
}
