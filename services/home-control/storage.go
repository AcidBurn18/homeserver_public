package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"
)

var devicesMu sync.Mutex

const devicesFile = "data/devices.json"

// devices contains the current Home Control state.
//
// The actual persistent copy lives in data/devices.json.
var devices []Device

// loadDevices loads devices from devices.json.
func loadDevices() error {
	data, err := os.ReadFile(devicesFile)

	if errors.Is(err, os.ErrNotExist) {
		// First run: start with an empty list.
		devices = []Device{}
		return nil
	}
	if err != nil {
		return err
	}

	devicesMu.Lock()
	defer devicesMu.Unlock()

	return json.Unmarshal(data, &devices)
}

// saveDevices writes the current devices to devices.json.
//
// The caller must hold devicesMu.
func saveDevices() error {
	data, err := json.MarshalIndent(
		devices,
		"",
		"    ",
	)

	if err != nil {
		return err
	}

	return os.WriteFile(
		devicesFile,
		data,
		0644,
	)
}

// findDevice searches the local device list by ID.
//
// The caller must hold devicesMu.
func findDevice(id string) *Device {
	for i := range devices {
		if devices[i].ID == id {
			return &devices[i]
		}
	}

	return nil
}

// AddDevice adds an AdGuard client to Home Control.
func AddDevice(id string) error {

	devicesMu.Lock()
	defer devicesMu.Unlock()

	// Don't allow duplicate devices.
	if findDevice(id) != nil {
		return fmt.Errorf(
			"device %q is already added",
			id,
		)
	}

	// Add the device.
	devices = append(devices, Device{
		ID:             id,
		Name:           id,
		YouTubeBlocked: false,
	})

	// Persist the new device.
	return saveDevices()
}
