package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

var adguard AdGuardClient

// GetClients retrieves configured clients from AdGuard.
func (a *AdGuardClient) GetClients() ([]AdGuardClientData, error) {
	url := a.BaseURL + "/control/clients"

	req, err := http.NewRequest(
		http.MethodGet,
		url,
		nil,
	)
	if err != nil {
		return nil, err
	}

	req.SetBasicAuth(
		a.Username,
		a.Password,
	)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"AdGuard returned HTTP %d",
			resp.StatusCode,
		)
	}

	var result AdGuardClientsResponse

	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		return nil, err
	}

	return result.Clients, nil
}

// UpdateClient sends an updated client configuration
// back to AdGuard.
func (a *AdGuardClient) UpdateClient(
	client AdGuardClientData,
) error {
	url := a.BaseURL + "/control/clients/update"

	requestBody := AdGuardClientUpdateRequest{
		Name: client.Name,
		Data: client,
	}

	data, err := json.Marshal(requestBody)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(
		http.MethodPost,
		url,
		bytes.NewBuffer(data),
	)
	if err != nil {
		return err
	}

	req.SetBasicAuth(
		a.Username,
		a.Password,
	)

	req.Header.Set(
		"Content-Type",
		"application/json",
	)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf(
			"AdGuard returned HTTP %d",
			resp.StatusCode,
		)
	}

	return nil
}

// / SetYouTubeBlocked blocks or unblocks YouTube
// for the specified AdGuard client.
func (a *AdGuardClient) SetYouTubeBlocked(
	clientID string,
	blocked bool,
) error {

	// Get the current clients from AdGuard.
	clients, err := a.GetClients()
	if err != nil {
		return err
	}

	var client *AdGuardClientData

	// Find the exact AdGuard client.
	//
	// clientID is our Device.ID, which is intentionally
	// the same as the AdGuard client name.
	for i := range clients {

		if clients[i].Name == clientID {
			client = &clients[i]
			break
		}
	}

	// The requested AdGuard client does not exist.
	if client == nil {
		return fmt.Errorf(
			"AdGuard client %q not found",
			clientID,
		)
	}

	// Add or remove YouTube from this client's
	// blocked services.
	if blocked {
		client.BlockedServices = addService(
			client.BlockedServices,
			"youtube",
		)
	} else {
		client.BlockedServices = removeService(
			client.BlockedServices,
			"youtube",
		)
	}

	// Use this client's own blocked-services list
	// instead of AdGuard's global list.
	client.UseGlobalBlockedServices = false

	// Send the complete updated client back to AdGuard.
	return a.UpdateClient(*client)
}

// addService adds a service if it isn't already present.
func addService(
	services []string,
	service string,
) []string {

	for _, existing := range services {
		if existing == service {
			return services
		}
	}

	return append(services, service)
}

// removeService removes a service from a slice.
func removeService(
	services []string,
	service string,
) []string {

	result := []string{}

	for _, existing := range services {
		if existing != service {
			result = append(result, existing)
		}
	}

	return result
}

// GetAvailableDevices returns all AdGuard clients
// and marks which ones are already managed by Home Control.
func (a *AdGuardClient) GetAvailableDevices() ([]AvailableDevice, error) {

	// Ask AdGuard for its current clients.
	clients, err := a.GetClients()
	if err != nil {
		return nil, err
	}

	// Read our current Home Control devices.
	devicesMu.Lock()
	defer devicesMu.Unlock()

	result := make([]AvailableDevice, 0)

	for _, client := range clients {

		alreadyAdded := false

		// Check whether this AdGuard client
		// already exists in Home Control.
		for _, device := range devices {
			if device.ID == client.Name {
				alreadyAdded = true
				break
			}
		}

		result = append(result, AvailableDevice{
			ID:           client.Name,
			Name:         client.Name,
			AlreadyAdded: alreadyAdded,
		})
	}

	return result, nil
}
