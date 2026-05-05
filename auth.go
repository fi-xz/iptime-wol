package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
)

// Authenticator handles the login process
type Authenticator struct {
	client    *HTTPClient
	configMgr *ConfigManager
	routerID  string
	routerPW  string
}

// NewAuthenticator creates a new Authenticator
func NewAuthenticator(client *HTTPClient, configMgr *ConfigManager, routerID, routerPW string) *Authenticator {
	return &Authenticator{
		client:    client,
		configMgr: configMgr,
		routerID:  routerID,
		routerPW:  routerPW,
	}
}

// Login attempts to authenticate with the router
// It handles captcha requirements recursively
func (a *Authenticator) Login(captchaText, captchaURL string) error {
	if a == nil {
		return errors.New("authenticator is nil")
	}

	if a.client == nil {
		return errors.New("http client is nil")
	}

	Info("Attempting login...")

	params := IptimeLoginParam{
		ID: a.routerID,
		PW: a.routerPW,
	}

	// Add captcha if provided
	if captchaText != "" && captchaURL != "" {
		params.Captcha = &CaptchaParam{
			URL:  captchaURL,
			Text: captchaText,
		}
		Debug("Login with captcha - URL: %s", captchaURL)
	}

	method := IptimeMethod{
		Method: MethodLogin,
		Params: params,
	}

	resp, err := a.client.Post("/cgi/service.cgi", method)
	if err != nil {
		return LogError(err, "login request failed")
	}

	result, err := a.client.ParseResponse(resp)
	if err != nil {
		return LogError(err, "failed to parse login response")
	}

	if result == nil {
		return errors.New("login response is nil")
	}

	// Check for successful login (no error)
	if !result.IsError() {
		Info("Login successful")
		return nil
	}

	// Handle specific error cases
	switch result.ErrorCode() {
	case ErrorCodeInsufficientParams:
		return a.handleInsufficientParams(result)
	case ErrorCodeUnauthenticated:
		return fmt.Errorf("authentication failed: invalid credentials")
	case ErrorCodeConfigError:
		return fmt.Errorf("router configuration error: %s", result.ErrorMessage())
	default:
		return fmt.Errorf("login failed: %s", result.ErrorMessage())
	}
}

// handleInsufficientParams handles the case where additional parameters (captcha) are needed
func (a *Authenticator) handleInsufficientParams(result *IptimeResponse) error {
	if result == nil || result.IptimeError == nil {
		return errors.New("insufficient params error without error details")
	}

	captchaRequired, err := a.checkCaptchaRequired(result)
	if err != nil {
		return LogError(err, "failed to check captcha requirement")
	}

	if !captchaRequired {
		return errors.New("login failed due to insufficient parameters, but captcha is not required")
	}

	// Captcha is required
	captchaURL, err := a.getCaptchaURL()
	if err != nil {
		return LogError(err, "failed to get captcha URL")
	}

	// Prompt user for captcha
	fullCaptchaURL := fmt.Sprintf("%s%s", a.client.baseURL, captchaURL)
	Info("Captcha required. Please open: %s", fullCaptchaURL)

	captchaText, err := a.promptForCaptcha()
	if err != nil {
		return LogError(err, "failed to read captcha input")
	}

	// Retry login with captcha
	return a.Login(captchaText, captchaURL)
}

// checkCaptchaRequired determines if captcha is needed based on error data
func (a *Authenticator) checkCaptchaRequired(result *IptimeResponse) (bool, error) {
	if result == nil || result.IptimeError == nil {
		return false, errors.New("cannot check captcha requirement: nil result")
	}

	rawDatas, ok := result.IptimeError.Data.([]any)
	if !ok {
		return false, errors.New("failed to parse error data: not an array")
	}

	if len(rawDatas) == 0 {
		return false, errors.New("no parameters provided in error response")
	}

	datas := make([]string, 0, len(rawDatas))
	for i, rawData := range rawDatas {
		strData, ok := rawData.(string)
		if !ok {
			return false, fmt.Errorf("failed to parse data at index %d: not a string", i)
		}
		datas = append(datas, strData)
	}

	return slices.Contains(datas, "captcha"), nil
}

// getCaptchaURL requests a new captcha URL from the router
func (a *Authenticator) getCaptchaURL() (string, error) {
	if a.client == nil {
		return "", errors.New("http client is nil")
	}

	method := IptimeMethod{
		Method: MethodNewCaptcha,
	}

	resp, err := a.client.Post("/cgi/service.cgi", method)
	if err != nil {
		return "", LogError(err, "failed to request captcha")
	}

	result, err := a.client.ParseResponse(resp)
	if err != nil {
		return "", LogError(err, "failed to parse captcha response")
	}

	if result == nil {
		return "", errors.New("captcha response is nil")
	}

	if result.IsError() {
		return "", fmt.Errorf("captcha request failed: %s", result.ErrorMessage())
	}

	url, ok := result.Result.(string)
	if !ok {
		return "", errors.New("captcha URL is not a string")
	}

	Debug("Got captcha URL: %s", url)
	return url, nil
}

// promptForCaptcha prompts the user to enter captcha text
func (a *Authenticator) promptForCaptcha() (string, error) {
	fmt.Print("Enter captcha text: ")
	reader := bufio.NewReader(os.Stdin)
	text, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(text), nil
}
