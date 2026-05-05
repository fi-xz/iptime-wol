package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
)

// AuthConfig stores authentication credentials and cookies
type AuthConfig struct {
	RouterIP       string                 `json:"router_ip"`
	RouterPort     int                    `json:"router_port"`
	RouterID       string                 `json:"router_id"`
	RouterPassword string                 `json:"router_password"`
	Cookies        map[string]CookieEntry `json:"cookies,omitempty"`
}

// CookieEntry represents a stored cookie
type CookieEntry struct {
	Name    string `json:"name"`
	Value   string `json:"value"`
	Domain  string `json:"domain"`
	Path    string `json:"path"`
	Expires int64  `json:"expires,omitempty"`
}

// ConfigManager handles loading and saving of configuration
type ConfigManager struct {
	configDir string
	authFile  string
}

// NewConfigManager creates a new ConfigManager with default paths
func NewConfigManager() (*ConfigManager, error) {
	configDir, err := getConfigDir()
	if err != nil {
		return nil, LogError(err, "failed to get config directory")
	}

	return &ConfigManager{
		configDir: configDir,
		authFile:  filepath.Join(configDir, "auth.json"),
	}, nil
}

// getConfigDir returns the appropriate config directory for the current OS
func getConfigDir() (string, error) {
	var configDir string

	// Check for XDG_CONFIG_HOME first (Linux/Unix standard)
	if xdgConfig := os.Getenv("XDG_CONFIG_HOME"); xdgConfig != "" {
		configDir = filepath.Join(xdgConfig, "iptime-wol")
	} else {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("failed to get user home directory: %w", err)
		}

		switch runtime.GOOS {
		case "windows":
			// Windows: %APPDATA%\iptime-wol
			configDir = filepath.Join(homeDir, "AppData", "Roaming", "iptime-wol")
		case "darwin":
			// macOS: ~/Library/Application Support/iptime-wol
			configDir = filepath.Join(homeDir, "Library", "Application Support", "iptime-wol")
		default:
			// Linux/Unix: ~/.config/iptime-wol
			configDir = filepath.Join(homeDir, ".config", "iptime-wol")
		}
	}

	return configDir, nil
}

// ensureConfigDir creates the config directory if it doesn't exist
func (cm *ConfigManager) ensureConfigDir() error {
	if err := os.MkdirAll(cm.configDir, 0700); err != nil {
		return LogErrorf(err, "failed to create config directory: %s", cm.configDir)
	}
	Debug("Config directory ensured: %s", cm.configDir)
	return nil
}

// LoadAuth loads authentication configuration from disk
func (cm *ConfigManager) LoadAuth() (*AuthConfig, error) {
	data, err := os.ReadFile(cm.authFile)
	if err != nil {
		if os.IsNotExist(err) {
			Debug("Auth file does not exist: %s", cm.authFile)
			return nil, nil
		}
		return nil, LogErrorf(err, "failed to read auth file: %s", cm.authFile)
	}

	var config AuthConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, LogErrorf(err, "failed to parse auth file: %s", cm.authFile)
	}

	Info("Loaded auth configuration from: %s", cm.authFile)
	return &config, nil
}

// SaveAuth saves authentication configuration to disk
func (cm *ConfigManager) SaveAuth(config *AuthConfig) error {
	if config == nil {
		return fmt.Errorf("cannot save nil config")
	}

	if err := cm.ensureConfigDir(); err != nil {
		return err
	}

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return LogError(err, "failed to marshal auth config")
	}

	// Write with restricted permissions (owner only)
	if err := os.WriteFile(cm.authFile, data, 0600); err != nil {
		return LogErrorf(err, "failed to write auth file: %s", cm.authFile)
	}

	Info("Saved auth configuration to: %s", cm.authFile)
	return nil
}

// DeleteAuth removes the saved authentication configuration
func (cm *ConfigManager) DeleteAuth() error {
	if err := os.Remove(cm.authFile); err != nil {
		if os.IsNotExist(err) {
			Debug("Auth file does not exist, nothing to delete")
			return nil
		}
		return LogErrorf(err, "failed to delete auth file: %s", cm.authFile)
	}

	Info("Deleted auth configuration: %s", cm.authFile)
	return nil
}

// AuthExists checks if saved authentication configuration exists
func (cm *ConfigManager) AuthExists() bool {
	_, err := os.Stat(cm.authFile)
	return err == nil
}

// ExportCookiesFromJar extracts cookies from an http.CookieJar
func ExportCookiesFromJar(jar http.CookieJar, routerURL string) map[string]CookieEntry {
	if jar == nil {
		Debug("Cookie jar is nil, cannot export cookies")
		return nil
	}

	parsedURL, err := url.Parse(routerURL)
	if err != nil {
		Warn("Failed to parse router URL for cookie export: %v", err)
		return nil
	}

	cookies := jar.Cookies(parsedURL)
	if len(cookies) == 0 {
		Debug("No cookies found in jar for URL: %s", routerURL)
		return nil
	}

	cookieMap := make(map[string]CookieEntry, len(cookies))
	for _, cookie := range cookies {
		cookieMap[cookie.Name] = CookieEntry{
			Name:    cookie.Name,
			Value:   cookie.Value,
			Domain:  cookie.Domain,
			Path:    cookie.Path,
			Expires: cookie.Expires.Unix(),
		}
		Debug("Exported cookie: %s", cookie.Name)
	}

	return cookieMap
}

// ImportCookiesToJar adds cookies to an http.CookieJar
func ImportCookiesToJar(jar http.CookieJar, cookieMap map[string]CookieEntry, routerURL string) {
	if jar == nil || len(cookieMap) == 0 {
		return
	}

	parsedURL, err := url.Parse(routerURL)
	if err != nil {
		Warn("Failed to parse router URL for cookie import: %v", err)
		return
	}

	httpCookies := make([]*http.Cookie, 0, len(cookieMap))
	for _, entry := range cookieMap {
		httpCookies = append(httpCookies, &http.Cookie{
			Name:  entry.Name,
			Value: entry.Value,
		})
		Debug("Imported cookie: %s", entry.Name)
	}

	jar.SetCookies(parsedURL, httpCookies)
}
