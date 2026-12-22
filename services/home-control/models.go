package main

// Device represents a device managed by Home Control.
type Device struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	YouTubeBlocked bool   `json:"youtubeBlocked"`
}

// ActionResponse is returned after a successful action.
type ActionResponse struct {
	Message string `json:"message"`
}

// AdGuardClient represents our connection to AdGuard Home.
type AdGuardClient struct {
	BaseURL  string
	Username string
	Password string
}

// AdGuardClientsResponse represents the response from:
//
// GET /control/clients
type AdGuardClientsResponse struct {
	Clients []AdGuardClientData `json:"clients"`
}

// AdGuardClientUpdateRequest represents the request body
// expected by:
//
// POST /control/clients/update
type AdGuardClientUpdateRequest struct {
	Name string            `json:"name"`
	Data AdGuardClientData `json:"data"`
}

// AdGuardClientData represents the AdGuard client configuration
// that we need to read and send back when updating a client.
type AdGuardClientData struct {
	SafeSearch               SafeSearch              `json:"safe_search"`
	BlockedServicesSchedule  BlockedServicesSchedule `json:"blocked_services_schedule"`
	Name                     string                  `json:"name"`
	BlockedServices          []string                `json:"blocked_services"`
	IDs                      []string                `json:"ids"`
	Tags                     []string                `json:"tags"`
	Upstreams                []string                `json:"upstreams"`
	FilteringEnabled         bool                    `json:"filtering_enabled"`
	ParentalEnabled          bool                    `json:"parental_enabled"`
	SafeBrowsingEnabled      bool                    `json:"safebrowsing_enabled"`
	SafeSearchEnabled        bool                    `json:"safesearch_enabled"`
	UseGlobalBlockedServices bool                    `json:"use_global_blocked_services"`
	UseGlobalSettings        bool                    `json:"use_global_settings"`
	IgnoreQueryLog           bool                    `json:"ignore_querylog"`
	IgnoreStatistics         bool                    `json:"ignore_statistics"`
	UpstreamsCacheSize       int                     `json:"upstreams_cache_size"`
	UpstreamsCacheEnabled    bool                    `json:"upstreams_cache_enabled"`
}

// SafeSearch represents AdGuard's safe-search configuration.
type SafeSearch struct {
	Enabled    bool `json:"enabled"`
	Bing       bool `json:"bing"`
	DuckDuckGo bool `json:"duckduckgo"`
	Ecosia     bool `json:"ecosia"`
	Google     bool `json:"google"`
	Pixabay    bool `json:"pixabay"`
	Yandex     bool `json:"yandex"`
	YouTube    bool `json:"youtube"`
}

// BlockedServicesSchedule represents AdGuard's schedule settings.
type BlockedServicesSchedule struct {
	TimeZone string `json:"time_zone"`
}

// AvailableDevice represents an AdGuard client
// that can be added to Home Control.
type AvailableDevice struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	AlreadyAdded bool   `json:"alreadyAdded"`
}

// AddDeviceRequest represents a request to add
// an AdGuard client to Home Control.
type AddDeviceRequest struct {
	ID string `json:"id"`
}
