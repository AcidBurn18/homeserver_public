package main

import (
	"fmt"
	"net/http"
	"os"
)

func loadAdGuardConfig() error {

	adguard.BaseURL = os.Getenv("ADGUARD_URL")
	adguard.Username = os.Getenv("ADGUARD_USERNAME")
	adguard.Password = os.Getenv("ADGUARD_PASSWORD")

	if adguard.BaseURL == "" {
		return fmt.Errorf("ADGUARD_URL is not set")
	}

	if adguard.Username == "" {
		return fmt.Errorf("ADGUARD_USERNAME is not set")
	}

	if adguard.Password == "" {
		return fmt.Errorf("ADGUARD_PASSWORD is not set")
	}

	return nil
}

func main() {
	// Load AdGuard configuration.
	err := loadAdGuardConfig()
	if err != nil {
		fmt.Println("AdGuard configuration error:", err)
		return
	}

	// Load devices from persistent storage.
	err = loadDevices()
	if err != nil {
		fmt.Println("Failed to load devices:", err)
		return
	}

	// Create the HTTP router.
	mux := http.NewServeMux()

	// Serve frontend JavaScript and CSS.
	fileServer := http.FileServer(
		http.Dir("./static"),
	)

	mux.Handle(
		"GET /static/",
		http.StripPrefix("/static/", fileServer),
	)

	// Web page.
	mux.HandleFunc(
		"GET /",
		homeHandler,
	)

	// API: return configured devices.
	mux.HandleFunc(
		"GET /api/devices",
		devicesHandler,
	)

	// API: block/unblock YouTube for a device.
	mux.HandleFunc(
		"POST /api/devices/{id}/youtube/{action}",
		youtubeHandler,
	)

	mux.HandleFunc(
		"GET /api/devices/available",
		availableDevicesHandler,
	)

	mux.HandleFunc(
		"POST /api/devices",
		addDeviceHandler,
	)

	fmt.Println("Home Control running on http://localhost:8080")

	err = http.ListenAndServe(":8080", mux)

	if err != nil {
		fmt.Println("Server failed:", err)
	}
}
