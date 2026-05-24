package client

import (
	"encoding/json"
	"fmt"
)

// APIError represents an error response from the VK Ads API.
type APIError struct {
	StatusCode int
	Code       string
	Message    string
	Fields     map[string]FieldError
}

// FieldError describes a validation error on a specific field.
type FieldError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type apiErrorResponse struct {
	Error struct {
		Code    string                `json:"code"`
		Message string                `json:"message"`
		Fields  map[string]FieldError `json:"fields"`
	} `json:"error"`
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("vk ads api error %s (HTTP %d): %s", e.Code, e.StatusCode, e.Message)
	}
	return fmt.Sprintf("vk ads api error (HTTP %d)", e.StatusCode)
}

func parseAPIError(statusCode int, body []byte) error {
	var resp apiErrorResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return fmt.Errorf("adsvkcom: HTTP %d: %s", statusCode, string(body))
	}
	return &APIError{
		StatusCode: statusCode,
		Code:       resp.Error.Code,
		Message:    resp.Error.Message,
		Fields:     resp.Error.Fields,
	}
}
