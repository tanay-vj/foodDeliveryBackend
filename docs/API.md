# API Documentation

## Base URL
```
http://localhost:8080
```

## Endpoints

### 1. User Management

#### Register User
**Endpoint:** `POST http://localhost:8080/api/users/register`

**Request Body:**
```json
{
  "name": "Rahul Kumar",
  "phone": "9876543210",
  "address": "123 Main Street, Bangalore"
}
```

**Response:** `201 Created`
```json
{
    "id": "user_rahul_kumar_1",
    "name": "Rahul Kumar",
    "phone": "9876543210",
    "address": "123 Main Street, Bangalore"
}
```

#### Get User
**Endpoint:** `GET http://localhost:8080/api/users?id={user_id}`

**Response:** `200 OK`

#### Get All Users
**Endpoint:** `GET http://localhost:8080/api/users/all`

**Response:** `200 OK` - Returns array of all registered users

---

### 2. Rider Management

#### Register Rider
**Endpoint:** `POST http://localhost:8080/api/riders/register`

**Request Body:**
```json
{
  "name": "Mike Rider",
  "phone": "9876543211",
  "vehicle_no": "KA01AB1234"
}
```

**Response:** `201 Created`

**Note:** Location defaults to (0, 0). Riders should update their location using the Update Rider Location endpoint when ready to accept orders.

#### Update Rider Location
**Endpoint:** `PUT http://localhost:8080/api/riders/location`

**Request Body:**
```json
{
  "rider_id": "rider_mike_1",
  "latitude": 12.9800,
  "longitude": 77.6000
}
```

**Response:** `200 OK`

#### Get Rider
**Endpoint:** `GET http://localhost:8080/api/riders?id={rider_id}`

**Response:** `200 OK`

---

### 3. Restaurant Management

#### Register Restaurant
**Endpoint:** `POST http://localhost:8080/api/restaurants/register`

**Request Body:**
```json
{
  "name": "Pizza Palace",
  "address": "456 Food Street",
  "latitude": 12.9716,
  "longitude": 77.5946
}
```

**Response:** `201 Created`

#### Get Restaurant
**Endpoint:** `GET http://localhost:8080/api/restaurants?id={restaurant_id}`

**Response:** `200 OK`

#### Get All Restaurants
**Endpoint:** `GET http://localhost:8080/api/restaurants/all`

**Response:** `200 OK` - Returns array of all restaurants

#### Add Menu Items
**Endpoint:** `POST http://localhost:8080/api/restaurants/menu/add`

**Request Body:**
```json
{
  "restaurant_id": "id",
  "items": [
    {
      "name": "Margherita Pizza",
      "description": "Classic cheese pizza",
      "price": 299.99
    },
    {
      "name": "Pepperoni Pizza",
      "description": "Spicy pepperoni pizza",
      "price": 399.99
    }
  ]
}
```

**Response:** `200 OK`

#### Get Menu
**Endpoint:** `GET http://localhost:8080/api/restaurants/menu?restaurant_id={restaurant_id}`

**Response:** `200 OK` - Returns array of menu items

---

### 4. Order Management

#### Place Order
**Endpoint:** `POST http://localhost:8080/api/orders/place`

**Request Body:**
```json
{
  "user_id": "user_john_doe_1",
  "restaurant_id": "restaurant_pizza_palace_1",
  "items": [
    {
      "menu_item_id": "item_margherita_pizza_1",
      "quantity": 2
    },
    {
      "menu_item_id": "item_pepperoni_pizza_2",
      "quantity": 1
    }
  ],
  "coupon_code": "SAVE20"
}
```

**Note:** Leave `coupon_code` as empty string `""` if no coupon is applied.

**Response:** `201 Created`
```json
{
  "id": "order_1",
  "user_id": "user_john_doe_1",
  "restaurant_id": "restaurant_pizza_palace_1",
  "rider_id": "rider_mike_1",
  "items": [...],
  "total_amount": 999.98,
  "discount": 199.99,
  "final_amount": 799.99,
  "status": "PLACED",
  "coupon_code": "SAVE20", //IF APPLIED
  "created_at": "2025-10-24T10:00:00Z"
}
```

#### Get Order
**Endpoint:** `GET http://localhost:8080/api/orders?id={order_id}`

**Response:** `200 OK`

#### Get User Order History
**Endpoint:** `GET http://localhost:8080/api/orders/history/user?user_id={user_id}`

**Response:** `200 OK` - Returns array of all orders placed by the user

#### Get Rider Order History
**Endpoint:** `GET http://localhost:8080/api/orders/history/rider?rider_id={rider_id}`

**Response:** `200 OK` - Returns array of completed (DELIVERED) orders by the rider

#### Mark Order as Delivered
**Endpoint:** `PUT http://localhost:8080/api/orders/delivered`

**Request Body:**
```json
{
  "order_id": "order_1",
  "rider_id": "rider_mike_rider_1"
}
```

**Response:** `200 OK`
```json
{
  "message": "Order marked as delivered",
  "order": {
    "id": "order_1",
    "status": "DELIVERED",
    ...
  }
}
```

**Note:** This also makes the rider available again for new orders.

---

### 5. Coupon Management (Bonus Feature)

#### Create Coupon
**Endpoint:** `POST http://localhost:8080/api/coupons/create`

**Request Body:**
```json
{
  "code": "SAVE20",
  "discount_percent": 20,
  "max_discount": 200
}
```

**Response:** `201 Created`
```json
{
  "code": "SAVE20",
  "discount_percent": 20,
  "max_discount": 200
}
```

---

## Order Status Flow

```
PLACED → DELIVERED
```

**Available Statuses:** 
- `PLACED` - Order placed and rider assigned
- `DELIVERED` - Order completed by rider

**Note:** Additional status transitions (ACCEPTED, PREPARING, READY, PICKED_UP, CANCELLED) can be added for future implementation.

---

## Error Responses

All endpoints return appropriate HTTP status codes:

- `200 OK` - Success
- `201 Created` - Resource created successfully
- `400 Bad Request` - Invalid request body or parameters
- `404 Not Found` - Resource not found
- `405 Method Not Allowed` - Wrong HTTP method
- `500 Internal Server Error` - Server error


## Testing with Postman

1. Start server: `go run main.go`
2. Set base URL: `http://localhost:8080`
3. Use JSON body for POST/PUT requests
4. Set header: `Content-Type: application/json`
5. Follow the order: Register entities → Add menu → Place order → View history
