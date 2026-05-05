package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"

	"charm.land/huh/v2"
)

// Command-line flags
var (
	routerIP       = flag.String("ip", "192.168.0.1", "Router IP address")
	routerPort     = flag.Int("port", 80, "Router port number")
	routerID       = flag.String("id", "admin", "Router login ID")
	routerPassword = flag.String("password", "admin", "Router login password")
	debugMode      = flag.Bool("debug", false, "Enable debug logging")
	skipSavePrompt = flag.Bool("no-save", false, "Skip the save credentials prompt")
	useSavedCreds  = flag.Bool("use-saved", true, "Use saved credentials if available")
)

func main() {
	flag.Parse()

	// Set up logging
	if *debugMode {
		SetLogLevel(LevelDebug)
		Debug("Debug logging enabled")
	}

	// Initialize configuration manager
	configMgr, err := NewConfigManager()
	if err != nil {
		Error("Failed to initialize config manager: %v", err)
		os.Exit(1)
	}

	// Try to load saved credentials
	authConfig, err := configMgr.LoadAuth()
	if err != nil {
		Warn("Failed to load saved credentials: %v", err)
	}

	// Determine which connection parameters and credentials to use
	ip, port, id, pw, shouldSave := determineConnectionParams(authConfig)

	// Create HTTP client with determined IP and port
	httpClient, err := NewHTTPClient(ip, port)
	if err != nil {
		Error("Failed to create HTTP client: %v", err)
		os.Exit(1)
	}
	defer httpClient.Close()

	// Import saved cookies if available
	if authConfig != nil && len(authConfig.Cookies) > 0 {
		Debug("Importing saved cookies")
		httpClient.SetCookies(authConfig.Cookies)
	}

	// Authenticate
	authenticator := NewAuthenticator(httpClient, configMgr, id, pw)
	if err := authenticator.Login("", ""); err != nil {
		Error("Authentication failed: %v", err)
		os.Exit(1)
	}

	Info("Login successful!")

	// Ask to save credentials if not already saved and user hasn't opted out
	if shouldSave && !*skipSavePrompt {
		if promptToSaveCredentials() {
			if err := saveCredentials(configMgr, httpClient, ip, port, id, pw); err != nil {
				Warn("Failed to save credentials: %v", err)
			}
		}
	}

	// Create router client
	routerClient, err := NewRouterClient(httpClient)
	if err != nil {
		Error("Failed to create router client: %v", err)
		os.Exit(1)
	}

	// Get WOL devices
	devices, err := routerClient.GetWolDevices()
	if err != nil {
		Error("Failed to get WOL devices: %v", err)
		os.Exit(1)
	}

	if len(devices) == 0 {
		Info("No WOL devices found on the router")
		os.Exit(0)
	}

	Info("Found %d WOL device(s)", len(devices))

	// Let user select a device
	selectedMac, err := selectDevice(devices)
	if err != nil {
		Error("Failed to select device: %v", err)
		os.Exit(1)
	}

	if selectedMac == "" {
		Info("No device selected, exiting")
		os.Exit(0)
	}

	Info("Selected device with MAC: %s", selectedMac)

	// Send WOL signal
	if err := routerClient.SendWolSignal(selectedMac); err != nil {
		Error("Failed to send WOL signal: %v", err)
		os.Exit(1)
	}

	Info("WOL signal sent successfully!")
}

// determineConnectionParams returns all connection parameters (IP, port, id, pw) and whether to prompt for saving
func determineConnectionParams(authConfig *AuthConfig) (ip string, port int, id, pw string, shouldSave bool) {
	// Check if user provided any connection params via command line
	flag.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "ip", "port", "id", "password":
			shouldSave = true
		}
	})

	// If using saved credentials and they exist
	if *useSavedCreds && authConfig != nil {
		// Use saved IP if not overridden by command line
		if !isFlagPassed("ip") && authConfig.RouterIP != "" {
			ip = authConfig.RouterIP
			Debug("Using saved router IP: %s", ip)
		} else {
			ip = *routerIP
		}

		// Use saved port if not overridden by command line
		if !isFlagPassed("port") && authConfig.RouterPort > 0 {
			port = authConfig.RouterPort
			Debug("Using saved router port: %d", port)
		} else {
			port = *routerPort
		}

		// Use saved credentials if not overridden by command line
		if !isFlagPassed("id") && authConfig.RouterID != "" {
			id = authConfig.RouterID
			Debug("Using saved router ID")
		} else {
			id = *routerID
		}

		if !isFlagPassed("password") && authConfig.RouterPassword != "" {
			pw = authConfig.RouterPassword
			Debug("Using saved router password")
		} else {
			pw = *routerPassword
		}

		// Don't prompt to save if we're already using saved credentials without any changes
		if !shouldSave {
			shouldSave = false
		}
	} else {
		// Use command line defaults or user-provided values
		ip = *routerIP
		port = *routerPort
		id = *routerID
		pw = *routerPassword
	}

	return ip, port, id, pw, shouldSave
}

// isFlagPassed checks if a flag was explicitly set by the user
func isFlagPassed(name string) bool {
	found := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == name {
			found = true
		}
	})
	return found
}

// promptToSaveCredentials asks the user if they want to save credentials
func promptToSaveCredentials() bool {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Would you like to save these credentials for future use? (y/n): ")

	response, err := reader.ReadString('\n')
	if err != nil {
		Warn("Failed to read user input: %v", err)
		return false
	}

	response = strings.TrimSpace(strings.ToLower(response))
	return response == "y" || response == "yes"
}

// saveCredentials saves the authentication configuration to disk
func saveCredentials(configMgr *ConfigManager, httpClient *HTTPClient, ip string, port int, id, pw string) error {
	if configMgr == nil {
		return fmt.Errorf("config manager is nil")
	}

	config := &AuthConfig{
		RouterIP:       ip,
		RouterPort:     port,
		RouterID:       id,
		RouterPassword: pw,
		Cookies:        httpClient.ExportCookies(),
	}

	if err := configMgr.SaveAuth(config); err != nil {
		return err
	}

	Info("Credentials saved successfully")
	return nil
}

// selectDevice presents a TUI for selecting a WOL device
func selectDevice(devices []WolDevice) (string, error) {
	if len(devices) == 0 {
		return "", fmt.Errorf("no devices to select from")
	}

	// Build options for the select field
	options := make([]huh.Option[string], len(devices))
	for i, device := range devices {
		displayName := device.Name
		if displayName == "" {
			displayName = "Unknown Device"
		}
		options[i] = huh.NewOption(
			fmt.Sprintf("%s (%s)", displayName, device.Mac),
			device.Mac,
		)
	}

	var selectedMac string
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Choose a device to wake up").
				Options(options...).
				Value(&selectedMac),
		),
	)

	if err := form.Run(); err != nil {
		return "", fmt.Errorf("form execution failed: %w", err)
	}

	return selectedMac, nil
}
