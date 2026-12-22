package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// homeHandler serves the main webpage.
func homeHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(
		w,
		r,
		"./templates/index.html",
	)
}

// devicesHandler returns all configured devices as JSON.
func devicesHandler(w http.ResponseWriter, r *http.Request) {

	devicesMu.Lock()
	defer devicesMu.Unlock()

	w.Header().Set(
		"Content-Type",
		"application/json; charset=utf-8",
	)

	if err := json.NewEncoder(w).Encode(devices); err != nil {
		http.Error(
			w,
			"Failed to encode devices",
			http.StatusInternalServerError,
		)
	}
}

// youtubeHandler handles:
//
// POST /api/devices/{id}/youtube/block
// POST /api/devices/{id}/youtube/unblock
func youtubeHandler(w http.ResponseWriter, r *http.Request) {

	deviceID := r.PathValue("id")
	action := r.PathValue("action")

	// Convert the URL action into a boolean state.
	var blocked bool

	switch action {
	case "block":
		blocked = true

	case "unblock":
		blocked = false

	default:
		http.Error(
			w,
			"Unknown action",
			http.StatusBadRequest,
		)
		return
	}

	// ----------------------------------------
	// 1. Read our local device.
	// ----------------------------------------

	devicesMu.Lock()

	device := findDevice(deviceID)

	if device == nil {
		devicesMu.Unlock()

		http.Error(
			w,
			"Device not found",
			http.StatusNotFound,
		)
		return
	}

	deviceName := device.Name
	adguardClientID := device.ID

	devicesMu.Unlock()

	// ----------------------------------------
	// 2. Change the real infrastructure.
	// ----------------------------------------

	err := adguard.SetYouTubeBlocked(
		adguardClientID,
		blocked,
	)

	if err != nil {
		http.Error(
			w,
			"Failed to update AdGuard: "+err.Error(),
			http.StatusBadGateway,
		)
		return
	}

	// ----------------------------------------
	// 3. Update our local state.
	// ----------------------------------------

	devicesMu.Lock()

	device = findDevice(deviceID)

	if device == nil {
		devicesMu.Unlock()

		http.Error(
			w,
			"Device disappeared",
			http.StatusInternalServerError,
		)
		return
	}

	device.YouTubeBlocked = blocked

	err = saveDevices()

	devicesMu.Unlock()

	if err != nil {
		http.Error(
			w,
			"Failed to save device state",
			http.StatusInternalServerError,
		)
		return
	}

	// ----------------------------------------
	// 4. Return success.
	// ----------------------------------------

	response := ActionResponse{
		Message: fmt.Sprintf(
			"YouTube %s for %s",
			action,
			deviceName,
		),
	}

	w.Header().Set(
		"Content-Type",
		"application/json; charset=utf-8",
	)

	json.NewEncoder(w).Encode(response)
}

// availableDevicesHandler returns AdGuard clients
// and whether Home Control already manages them.
func availableDevicesHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	devices, err := adguard.GetAvailableDevices()

	if err != nil {
		http.Error(
			w,
			"Failed to get available devices: "+err.Error(),
			http.StatusBadGateway,
		)
		return
	}

	w.Header().Set(
		"Content-Type",
		"application/json; charset=utf-8",
	)

	if err := json.NewEncoder(w).Encode(devices); err != nil {
		http.Error(
			w,
			"Failed to encode available devices",
			http.StatusInternalServerError,
		)
	}
}

// addDeviceHandler adds an existing AdGuard client
// to Home Control.
func addDeviceHandler(
	w http.ResponseWriter,
	r *http.Request,
) {

	var request AddDeviceRequest

	// Read JSON from the request body.
	err := json.NewDecoder(r.Body).Decode(&request)

	if err != nil {
		http.Error(
			w,
			"Invalid request body",
			http.StatusBadRequest,
		)
		return
	}

	if request.ID == "" {
		http.Error(
			w,
			"Device ID is required",
			http.StatusBadRequest,
		)
		return
	}

	// Verify that this client actually exists
	// in AdGuard before adding it locally.
	clients, err := adguard.GetClients()

	if err != nil {
		http.Error(
			w,
			"Failed to get AdGuard clients: "+err.Error(),
			http.StatusBadGateway,
		)
		return
	}

	found := false

	for _, client := range clients {
		if client.Name == request.ID {
			found = true
			break
		}
	}

	if !found {
		http.Error(
			w,
			"AdGuard client not found",
			http.StatusNotFound,
		)
		return
	}

	// Add the device to Home Control.
	err = AddDevice(request.ID)

	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusConflict,
		)
		return
	}

	w.Header().Set(
		"Content-Type",
		"application/json; charset=utf-8",
	)

	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(
		ActionResponse{
			Message: fmt.Sprintf(
				"Device %s added",
				request.ID,
			),
		},
	)
}
