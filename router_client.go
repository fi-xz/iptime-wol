package main

import (
	"fmt"
)

// RouterClient provides methods for interacting with the iptime router
type RouterClient struct {
	httpClient *HTTPClient
}

// NewRouterClient creates a new RouterClient with the given HTTP client
func NewRouterClient(httpClient *HTTPClient) (*RouterClient, error) {
	if httpClient == nil {
		return nil, fmt.Errorf("http client cannot be nil")
	}
	return &RouterClient{httpClient: httpClient}, nil
}

// GetWolDevices retrieves the list of registered Wake-on-LAN devices
func (rc *RouterClient) GetWolDevices() ([]WolDevice, error) {
	if rc == nil || rc.httpClient == nil {
		return nil, fmt.Errorf("router client is not initialized")
	}

	method := IptimeMethod{
		Method: MethodWolShow,
	}

	resp, err := rc.httpClient.Post("/cgi/service.cgi", method)
	if err != nil {
		return nil, LogError(err, "failed to request WOL devices")
	}

	result, err := rc.httpClient.ParseResponse(resp)
	if err != nil {
		return nil, LogError(err, "failed to parse WOL devices response")
	}

	if result == nil {
		return nil, fmt.Errorf("WOL devices response is nil")
	}

	if result.IsError() {
		return nil, fmt.Errorf("failed to get WOL devices: %s", result.ErrorMessage())
	}

	devices, err := parseWolDevices(result.Result)
	if err != nil {
		return nil, LogError(err, "failed to parse WOL device data")
	}

	Debug("Retrieved %d WOL devices", len(devices))
	return devices, nil
}

// SendWolSignal sends a Wake-on-LAN signal to the specified MAC address
func (rc *RouterClient) SendWolSignal(mac string) error {
	if rc == nil || rc.httpClient == nil {
		return fmt.Errorf("router client is not initialized")
	}

	if mac == "" {
		return fmt.Errorf("MAC address cannot be empty")
	}

	method := IptimeMethod{
		Method: MethodWolSignal,
		Params: []string{mac},
	}

	resp, err := rc.httpClient.Post("/cgi/service.cgi", method)
	if err != nil {
		return LogErrorf(err, "failed to send WOL signal to %s", mac)
	}

	result, err := rc.httpClient.ParseResponse(resp)
	if err != nil {
		return LogError(err, "failed to parse WOL signal response")
	}

	if result == nil {
		return fmt.Errorf("WOL signal response is nil")
	}

	if result.IsError() {
		return fmt.Errorf("failed to send WOL signal: %s", result.ErrorMessage())
	}

	// Check for successful result
	if resultStr, ok := result.Result.(string); !ok || resultStr != "done" {
		Warn("Unexpected WOL signal result: %v", result.Result)
		return fmt.Errorf("unexpected response from router: %v", result.Result)
	}

	Info("WOL signal sent successfully to %s", mac)
	return nil
}

// parseWolDevices parses the raw device list from the API response
func parseWolDevices(rawResult any) ([]WolDevice, error) {
	if rawResult == nil {
		return nil, fmt.Errorf("device list is nil")
	}

	wolDevices, ok := rawResult.([]any)
	if !ok {
		return nil, fmt.Errorf("device list is not an array, got %T", rawResult)
	}

	if len(wolDevices) == 0 {
		Debug("No WOL devices found")
		return []WolDevice{}, nil
	}

	parsedDevices := make([]WolDevice, 0, len(wolDevices))
	for i, device := range wolDevices {
		deviceMap, ok := device.(map[string]any)
		if !ok {
			Warn("Failed to parse WOL device at index %d: not a map", i)
			continue
		}

		mac, _ := deviceMap["mac"].(string)
		name, _ := deviceMap["pcname"].(string)

		if mac == "" {
			Warn("WOL device at index %d has empty MAC address", i)
			continue
		}

		parsedDevices = append(parsedDevices, WolDevice{
			Mac:  mac,
			Name: name,
		})
		Debug("Parsed WOL device: %s (%s)", name, mac)
	}

	return parsedDevices, nil
}
