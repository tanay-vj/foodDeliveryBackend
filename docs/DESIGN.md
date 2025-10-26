# Design Document - Food Delivery Backend

## Table of Contents
1. [Overview](#overview)
2. [Architecture](#architecture)
3. [Assumptions](#assumptions)
4. [Data Models](#data-models)
5. [Implementation Details](#implementation-details)
6. [Features Implemented](#features-implemented)
7. [Scalability Considerations](#scalability-considerations)
8. [Future Enhancements](#future-enhancements)

---

## Overview

This is a backend system for a food delivery service (similar to Swiggy/Zomato) built with Go, using standard library components without external frameworks. The system follows MVC architecture pattern with clear separation of concerns.

### Technology Stack
- **Language:** Go 1.23
- **Architecture:** MVC (Model-View-Controller)
- **HTTP Server:** Standard `net/http`
- **Storage:** In-memory (maps with mutex for thread-safety)
- **ID Generation:** Counter-based readable IDs (user_john_1, order_1)

---

## Architecture

### Layer Structure

```
┌─────────────────────────────────────┐
│         HTTP Layer (main.go)        │
│        Route Configuration          │
└─────────────┬───────────────────────┘
              │
┌─────────────▼───────────────────────┐
│         Handlers Layer              │
│   (HTTP Request/Response Logic)     │
│  user_handler, rider_handler, etc.  │
└─────────────┬───────────────────────┘
              │
┌─────────────▼───────────────────────┐
│         Services Layer              │
│      (Business Logic)               │
│  user_service, order_service, etc.  │
└─────────────┬───────────────────────┘
              │
┌─────────────▼───────────────────────┐
│      Repository Layer               │
│      (Data Access)                  │
│       memory_store.go               │
└─────────────┬───────────────────────┘
              │
┌─────────────▼───────────────────────┐
│         Models Layer                │
│      (Data Structures)              │
│   user, rider, restaurant, order    │
└─────────────────────────────────────┘
```

### Design Principles

1. **Separation of Concerns:** Each layer has a distinct responsibility
2. **Dependency Injection:** Services are injected into handlers
3. **Repository Pattern:** Data access abstracted in memory_store
4. **Thread-Safe Writes:** Mutex locks protect critical write operations
5. **RESTful API:** Standard HTTP methods and status codes

---

## Assumptions

### Business Logic

1. **User Registration:** 
   - Phone is unique identifier

2. **Rider Assignment:**
   - Currently assigns first available rider
   - Riders become unavailable after accepting an order

3. **Restaurant Menu:**
   - Menu items are added after restaurant registration
   - All items have prices in same currency

4. **Order Flow:**
   - Orders are automatically assigned riders on placement

5. **Coupon System:**
   - One coupon per order
   - Percentage-based discount with max cap
   - No minimum order validation for simplicity

### Technical Assumptions

1. **Concurrency:** Multiple requests handled safely with mutexes
2. **Data Persistence:** In-memory storage

---

## Data Models

### Entity Relationship

```
User ──1:N── Order ──N:1── Restaurant
               │
               │
            N:1│
               │
            Rider

Order ──N:M── MenuItem (through OrderItem)
Order ──N:1── Coupon
```

### Data Storage

**Current:**
- In-memory storage using Go maps
- Thread-safe with `sync.RWMutex`

**Production:**
- MySQL for Data Storage
- Proper indexing and foreign key relationships

---

## Implementation Details

### 1. Nearest Rider Algorithm

**Current:**
Returns first available rider from the list.

**Production:**
- Calculate actual distance using coordinates
- Use geospatial indexing (PostGIS/Redis Geo) for efficiency

### 2. Restaurant Suggestion (Not Implemented)

**Concept:**
Filter restaurants by estimated delivery time based on distance or Cuisine-based filtering.

### 3. Coupon System

**Implementation:**
- Percentage-based discount (e.g., 20% off)
- Max discount cap (e.g., max ₹200 off)
- Simple validation: checks if coupon code exists

**Future Enhancements:**
- Active/Inactive status toggle for coupons
- Minimum order amount requirement
- Expiry dates

---

## Features Implemented

### ✅ Mandatory (8/10)

1. ✅ Register User
2. ✅ Register Rider with location tracking
3. ✅ Register Restaurant with geolocation
4. ✅ Menu management
5. ✅ Place order with automatic rider assignment
6. ✅ Update rider location
7. ✅ User order history
8. ✅ Rider order history

### ⏸️ Pending (2/10)

9. ⏸️ Suggest Restaurants
10. ⏸️ Find Nearest Rider - Simplified (first available)

### ⭐ Bonus (1)

1. ✅ Coupon System with percentage discount
2. ⏸️ **Time Estimation** - Not implemented
3. ⏸️ **Rating System** - Not implemented

---

## Scalability Considerations

### Current Limitations

1. In-memory storage - data lost on restart
2. Linear search for nearest rider
3. Single server instance

### Production Approach

- **Database:** Proper DB with read replicas
- **Caching:** Redis for menus and rider locations
- **Scaling:** Load balancer with multiple app servers
- **Geospatial:** PostGIS/Redis Geo for nearest rider queries
- **Async:** Message queues for notifications

---

## Future Enhancements

- Authentication (JWT)
- Real-time tracking (WebSockets)
- Payment integration
- Search and filters
- Rating system
- Additional order status transitions (ACCEPTED, PREPARING, READY, PICKED_UP, CANCELLED)

---
