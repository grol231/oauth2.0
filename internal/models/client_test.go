package models

import (
	"testing"
)

func TestClient_HasGrantType(t *testing.T) {
	client := &Client{
		GrantTypes: []string{"authorization_code", "refresh_token"},
	}

	tests := []struct {
		grantType string
		expected  bool
	}{
		{"authorization_code", true},
		{"refresh_token", true},
		{"client_credentials", false},
		{"", false},
	}

	for _, test := range tests {
		result := client.HasGrantType(test.grantType)
		if result != test.expected {
			t.Errorf("HasGrantType(%s) = %v, expected %v", test.grantType, result, test.expected)
		}
	}
}

func TestClient_HasScope(t *testing.T) {
	client := &Client{
		Scopes: []string{"read", "write", "admin"},
	}

	tests := []struct {
		scope    string
		expected bool
	}{
		{"read", true},
		{"write", true},
		{"admin", true},
		{"delete", false},
		{"", false},
	}

	for _, test := range tests {
		result := client.HasScope(test.scope)
		if result != test.expected {
			t.Errorf("HasScope(%s) = %v, expected %v", test.scope, result, test.expected)
		}
	}
}

func TestClient_IsValidRedirectURI(t *testing.T) {
	client := &Client{
		RedirectURIs: []string{"https://example.com/callback", "https://test.com/oauth"},
	}

	tests := []struct {
		uri      string
		expected bool
	}{
		{"https://example.com/callback", true},
		{"https://test.com/oauth", true},
		{"https://example.com/other", false},
		{"http://example.com/callback", false},
		{"", false},
	}

	for _, test := range tests {
		result := client.IsValidRedirectURI(test.uri)
		if result != test.expected {
			t.Errorf("IsValidRedirectURI(%s) = %v, expected %v", test.uri, result, test.expected)
		}
	}
}