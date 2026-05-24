package types

import "encoding/json"

// User represents the authenticated API user.
type User struct {
	ID            int64           `json:"id"`
	Username      string          `json:"username"`
	Email         string          `json:"email"`
	Status        string          `json:"status"`
	Language      string          `json:"language"`
	FirstName     string          `json:"firstname"`
	LastName      string          `json:"lastname"`
	Currency      string          `json:"currency"`
	InfoCurrency  string          `json:"info_currency"`
	Types         []string        `json:"types"`
	EmailSettings json.RawMessage `json:"email_settings,omitempty"`
	Mailings      json.RawMessage `json:"mailings,omitempty"`
	Regions       json.RawMessage `json:"regions,omitempty"`
	ORD           json.RawMessage `json:"ord,omitempty"`
}

// AgencyClient represents a client of an advertising agency.
type AgencyClient struct {
	AccessType string           `json:"access_type"`
	Status     string           `json:"status"`
	User       AgencyClientUser `json:"user"`
}

// AgencyClientUser holds user details for an agency client.
type AgencyClientUser struct {
	ID               int64           `json:"id"`
	Username         string          `json:"username"`
	Status           string          `json:"status"`
	AdditionalEmails []string        `json:"additional_emails,omitempty"`
	AdditionalInfo   json.RawMessage `json:"additional_info,omitempty"`
	Account          json.RawMessage `json:"account,omitempty"`
}
