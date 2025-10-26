# 🍔 Food Delivery Backend - PolarisR2

Backend system for food delivery services (like Swiggy/Zomato) built with Go.

## 📋 Table of Contents
- [Features](#features)
- [Architecture](#architecture)
- [Prerequisites](#prerequisites)
- [Installation](#installation)
- [Running the Application](#running-the-application)
- [API Testing](#api-testing)
- [Project Structure](#project-structure)
- [Documentation](#documentation)

---

## ✨ Features

### Implemented (8 Mandatory + 1 Bonus)

✅ **User Management**
- Register users with contact details and address

✅ **Rider Management**
- Register delivery riders with vehicle information
- Update rider location in real-time

✅ **Restaurant Management**
- Register restaurants with geolocation
- Add and manage restaurant menus

✅ **Order Management**
- Place orders with multiple items
- Automatic rider assignment
- View user order history
- View rider delivery history

✅ **Coupon System (Bonus)**
- Create discount coupons
- Apply coupons during order placement
- Percentage-based discounts with max cap

### Design Documentation Available

📝 **Restaurant Suggestion Algorithm** - Filter by cuisine and delivery time estimation  
📝 **Nearest Rider Algorithm** - Haversine distance calculation and geospatial indexing  
📝 **Scalability Strategies** - Database design, caching, microservices architecture

---

## 🏗️ Architecture

**Pattern:** MVC (Model-View-Controller) with Service Layer

```
main.go → handlers/ → services/ → repository/ → models/
   ↓         ↓           ↓            ↓           ↓
  HTTP    Request    Business      Data       Data
  Server  Handling   Logic         Access    Structures
```

**Key Design Decisions:**
- **No Framework:** Uses standard `net/http` for simplicity
- **In-Memory Storage:** Thread-safe maps with mutex locks
- **RESTful API:** Standard HTTP methods and status codes
- **Dependency Injection:** Services injected into handlers

---

## 🔧 Prerequisites

- **Go 1.23** or higher
- **Postman** for API testing

---

## 🚀 Running the Application

### Start the server

go run main.go


**Expected Output:**
```
🚀 Food Delivery Backend Server started on port 8080
📚 API Documentation: See docs/API.md
⚡ Ready to accept requests!
```

The server will be running at: **http://localhost:8080**

---

## 🧪 API Testing

### Testing with Postman

The API can be tested using Postman. 

**Recommended Test Flow:**
1. Register User
2. Register Rider
3. Register Restaurant
4. Add Menu Items to Restaurant
5. Create Coupon (optional)
6. Place Order (with optional coupon)
7. Mark Order as Delivered
8. View User Order History
9. View Rider Order History

**Complete API documentation with request/response examples:**  
📖 **[docs/API.md](docs/API.md)**

---

## 📁 Project Structure

```
PolarisR2/
├── main.go                      # Entry point, HTTP server setup
├── go.mod                       # Go module definition
├── go.sum                       # Dependency checksums
│
├── models/                      # Data structures
│   ├── user.go                  # User entity
│   ├── rider.go                 # Rider entity
│   ├── restaurant.go            # Restaurant & MenuItem entities
│   ├── order.go                 # Order & OrderItem entities
│   └── coupon.go                # Coupon entity
│
├── handlers/                    # HTTP request handlers
│   ├── user_handler.go          # User endpoints
│   ├── rider_handler.go         # Rider endpoints
│   ├── restaurant_handler.go    # Restaurant endpoints
│   └── order_handler.go         # Order & coupon endpoints
│
├── services/                    # Business logic
│   ├── user_service.go          # User operations
│   ├── rider_service.go         # Rider operations & nearest rider logic
│   ├── restaurant_service.go    # Restaurant & menu operations
│   └── order_service.go         # Order placement & coupon validation
│
├── repository/                  # Data access layer
│   └── memory_store.go          # In-memory storage with mutex
│
└── docs/                        # Documentation
    ├── API.md                   # Complete API reference
    └── DESIGN.md                # Design document & scalability
```

---

## 📚 Documentation

### [API Documentation](docs/API.md)
Complete API reference with:
- All endpoints with request/response examples
- Postman testing instructions
- Error handling details

### [Design Document](docs/DESIGN.md)
Comprehensive design covering:
- Architecture & design principles
- Assumptions & business logic
- Database schema design for production
- Implementation details (algorithms)
- Scalability strategies (caching, sharding, microservices)
- Future enhancement roadmap

---

## 🎯 Implementation Status

| Feature | Status | Notes |
|---------|--------|-------|
| Register User | ✅ | Full implementation |
| Register Rider | ✅ | With location tracking |
| Register Restaurant | ✅ | With geolocation |
| Provide Menu | ✅ | Add/Get menu items |
| Accept Order | ✅ | With auto rider assignment |
| Update Rider Location | ✅ | Real-time updates |
| User Order History | ✅ | Complete tracking |
| Rider Order History | ✅ | Completed orders only |
| **Suggest Restaurants** | 📝 | Algorithm in DESIGN.md |
| **Find Nearest Rider** | ⚠️ | Simplified version + algorithm in DESIGN.md |
| Coupon System (Bonus) | ✅ | Percentage discount with validations |


---

## 🚀 Next Steps for Production

1. **Database Integration:** Replace in-memory with DB
2. **Authentication:** JWT tokens with role-based access
3. **Testing:** Add unit and integration tests
4. **Caching:** Redis for hot data

See detailed roadmap in [docs/DESIGN.md](docs/DESIGN.md)

---
