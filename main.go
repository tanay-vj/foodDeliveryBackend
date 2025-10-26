package main

import (
	"fmt"
	"log"
	"net/http"
	"polarisR2/handlers"
	"polarisR2/repository"
	"polarisR2/services"
)

func main() {
	// Initialize in-memory store
	store := repository.NewMemoryStore()

	// Initialize services
	userService := services.NewUserService(store)
	riderService := services.NewRiderService(store)
	restaurantService := services.NewRestaurantService(store)
	orderService := services.NewOrderService(store, riderService, restaurantService)

	// Initialize handlers
	userHandler := handlers.NewUserHandler(userService)
	riderHandler := handlers.NewRiderHandler(riderService)
	restaurantHandler := handlers.NewRestaurantHandler(restaurantService)
	orderHandler := handlers.NewOrderHandler(orderService)

	// Setup routes
	mux := http.NewServeMux()

	// User endpoints
	mux.HandleFunc("/api/users/register", userHandler.RegisterUser)
	mux.HandleFunc("/api/users", userHandler.GetUser)
	mux.HandleFunc("/api/users/all", userHandler.GetAllUsers)

	// Rider endpoints
	mux.HandleFunc("/api/riders/register", riderHandler.RegisterRider)
	mux.HandleFunc("/api/riders/location", riderHandler.UpdateLocation)
	mux.HandleFunc("/api/riders", riderHandler.GetRider)

	// Restaurant endpoints
	mux.HandleFunc("/api/restaurants/register", restaurantHandler.RegisterRestaurant)
	mux.HandleFunc("/api/restaurants/menu/add", restaurantHandler.AddMenuItems)
	mux.HandleFunc("/api/restaurants/menu", restaurantHandler.GetMenu)
	mux.HandleFunc("/api/restaurants", restaurantHandler.GetRestaurant)
	mux.HandleFunc("/api/restaurants/all", restaurantHandler.GetAllRestaurants)

	// Order endpoints
	mux.HandleFunc("/api/orders/place", orderHandler.PlaceOrder)
	mux.HandleFunc("/api/orders", orderHandler.GetOrder)
	mux.HandleFunc("/api/orders/history/user", orderHandler.GetUserOrderHistory)
	mux.HandleFunc("/api/orders/history/rider", orderHandler.GetRiderOrderHistory)
	mux.HandleFunc("/api/orders/delivered", orderHandler.MarkOrderDelivered)

	// Coupon endpoints (Bonus Feature)
	mux.HandleFunc("/api/coupons/create", orderHandler.CreateCoupon)

	// Start server
	port := "8080"
	fmt.Printf("🚀 Food Delivery Backend Server started on port %s\n", port)
	fmt.Println("📚 API Documentation: See docs/API.md")
	fmt.Println("⚡ Ready to accept requests!")

	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
