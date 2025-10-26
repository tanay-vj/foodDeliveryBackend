package handlers

import (
	"encoding/json"
	"net/http"
	"polarisR2/services"
)

// RiderHandler handles rider-related HTTP requests
type RiderHandler struct {
	service *services.RiderService
}

// NewRiderHandler creates a new rider handler
func NewRiderHandler(service *services.RiderService) *RiderHandler {
	return &RiderHandler{service: service}
}

// RegisterRiderRequest represents the request body for rider registration
type RegisterRiderRequest struct {
	Name      string `json:"name"`
	Phone     string `json:"phone"`
	VehicleNo string `json:"vehicle_no"`
}

// UpdateLocationRequest represents the request body for updating rider location
type UpdateLocationRequest struct {
	RiderID   string  `json:"rider_id"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// RegisterRider handles rider registration
func (h *RiderHandler) RegisterRider(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req RegisterRiderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	rider, err := h.service.RegisterRider(req.Name, req.Phone, req.VehicleNo, 0, 0)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(rider)
}

// UpdateLocation handles updating a rider's location
func (h *RiderHandler) UpdateLocation(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req UpdateLocationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	err := h.service.UpdateLocation(req.RiderID, req.Latitude, req.Longitude)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Location updated successfully"})
}

// GetRider handles retrieving a rider by ID
func (h *RiderHandler) GetRider(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	riderID := r.URL.Query().Get("id")
	if riderID == "" {
		http.Error(w, "Rider ID is required", http.StatusBadRequest)
		return
	}

	rider, err := h.service.GetRider(riderID)
	if err != nil {
		http.Error(w, "Rider not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(rider)
}
