package main

// Iptime API method constants
const (
	MethodLogin       = "session/login"
	MethodSessionInfo = "session/info"
	MethodNewCaptcha  = "captcha/new"
	MethodWolShow     = "wol/show"
	MethodWolSignal   = "wol/signal"
)

// Error codes from iptime API
const (
	ErrorCodeConfigError        = -31996
	ErrorCodeInsufficientParams = -31997
	ErrorCodeUnauthenticated    = -31998
	ErrorCodeInvalidParams      = -32602
)

// IptimeResponse represents the standard API response from iptime router
type IptimeResponse struct {
	Result      any          `json:"result"`
	IptimeError *IptimeError `json:"error,omitempty"`
}

// IptimeMethod represents an API method call
type IptimeMethod struct {
	Method string `json:"method"`
	Params any    `json:"params"`
}

// IptimeLoginParam represents login request parameters
type IptimeLoginParam struct {
	ID      string        `json:"id"`
	PW      string        `json:"pw"`
	Captcha *CaptchaParam `json:"captcha,omitempty"`
}

// CaptchaParam represents captcha verification parameters
type CaptchaParam struct {
	URL  string `json:"url"`
	Text string `json:"text"`
}

// IptimeError represents an error response from the API
type IptimeError struct {
	Code    int    `json:"code"`
	Data    any    `json:"data"`
	Message string `json:"message"`
}

// WolDevice represents a Wake-on-LAN registered device
type WolDevice struct {
	Mac  string `json:"mac"`
	Name string `json:"pcname"`
}

// IsError checks if the response contains an error
func (r *IptimeResponse) IsError() bool {
	return r != nil && r.IptimeError != nil
}

// ErrorCode returns the error code if present, 0 otherwise
func (r *IptimeResponse) ErrorCode() int {
	if r != nil && r.IptimeError != nil {
		return r.IptimeError.Code
	}
	return 0
}

// ErrorMessage returns the error message if present, empty string otherwise
func (r *IptimeResponse) ErrorMessage() string {
	if r != nil && r.IptimeError != nil {
		return r.IptimeError.Message
	}
	return ""
}
