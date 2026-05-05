package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"time"
)

// HTTPClient wraps the standard http.Client with additional functionality
type HTTPClient struct {
	client  *http.Client
	baseURL string
	referer string
}

// NewHTTPClient creates a new HTTPClient with the given router configuration
func NewHTTPClient(routerIP string, routerPort int) (*HTTPClient, error) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, LogError(err, "failed to create cookie jar")
	}

	baseURL := fmt.Sprintf("http://%s:%d", routerIP, routerPort)

	return &HTTPClient{
		client: &http.Client{
			Timeout: 30 * time.Second,
			Jar:     jar,
		},
		baseURL: baseURL,
		referer: fmt.Sprintf("%s/ui", baseURL),
	}, nil
}

// GetCookieJar returns the underlying cookie jar
func (c *HTTPClient) GetCookieJar() http.CookieJar {
	if c == nil || c.client == nil {
		return nil
	}
	return c.client.Jar
}

// SetCookies imports cookies from a map into the cookie jar
func (c *HTTPClient) SetCookies(cookieMap map[string]CookieEntry) {
	if c == nil {
		return
	}
	ImportCookiesToJar(c.client.Jar, cookieMap, c.baseURL)
}

// ExportCookies exports cookies from the jar as a map
func (c *HTTPClient) ExportCookies() map[string]CookieEntry {
	if c == nil {
		return nil
	}
	return ExportCookiesFromJar(c.client.Jar, c.baseURL)
}

// Post sends a POST request to the specified endpoint with the given body
func (c *HTTPClient) Post(endpoint string, body any) (*http.Response, error) {
	if c == nil {
		return nil, fmt.Errorf("http client is nil")
	}

	url := c.baseURL + endpoint

	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, LogErrorf(err, "failed to marshal request body")
		}
		bodyReader = bytes.NewReader(data)
		Debug("POST %s - Body: %s", endpoint, string(data))
	} else {
		Debug("POST %s", endpoint)
	}

	req, err := http.NewRequest(http.MethodPost, url, bodyReader)
	if err != nil {
		return nil, LogErrorf(err, "failed to create POST request to %s", endpoint)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Referer", c.referer)

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, LogErrorf(err, "failed to execute POST request to %s", endpoint)
	}

	Debug("POST %s - Status: %d", endpoint, resp.StatusCode)
	return resp, nil
}

// ParseResponse parses an HTTP response into an IptimeResponse
func (c *HTTPClient) ParseResponse(resp *http.Response) (*IptimeResponse, error) {
	if resp == nil {
		return nil, fmt.Errorf("response is nil")
	}

	defer func() {
		if err := resp.Body.Close(); err != nil {
			Warn("Failed to close response body: %v", err)
		}
	}()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, LogError(err, "failed to read response body")
	}

	Debug("Response body: %s", string(body))

	var result IptimeResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, LogErrorf(err, "failed to parse JSON response: %s", string(body))
	}

	return &result, nil
}

// ServiceURL returns the full URL for the service CGI endpoint
func (c *HTTPClient) ServiceURL() string {
	if c == nil {
		return ""
	}
	return c.baseURL + "/cgi/service.cgi"
}

// Close cleans up resources (currently a no-op but good for future extensibility)
func (c *HTTPClient) Close() error {
	// No resources to clean up currently
	return nil
}
