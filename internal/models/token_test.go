package models

import (
	"testing"
	"time"
)

func TestToken_IsExpired(t *testing.T) {
	now := time.Now()
	
	tests := []struct {
		name      string
		expiresAt time.Time
		expected  bool
	}{
		{
			name:      "not expired",
			expiresAt: now.Add(1 * time.Hour),
			expected:  false,
		},
		{
			name:      "expired",
			expiresAt: now.Add(-1 * time.Hour),
			expected:  true,
		},
		{
			name:      "expires now",
			expiresAt: now,
			expected:  true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			token := &Token{
				ExpiresAt: test.expiresAt,
			}
			
			result := token.IsExpired()
			if result != test.expected {
				t.Errorf("IsExpired() = %v, expected %v", result, test.expected)
			}
		})
	}
}

func TestToken_HasScope(t *testing.T) {
	token := &Token{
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
		result := token.HasScope(test.scope)
		if result != test.expected {
			t.Errorf("HasScope(%s) = %v, expected %v", test.scope, result, test.expected)
		}
	}
}

func TestToken_IsValid(t *testing.T) {
	now := time.Now()
	
	tests := []struct {
		name      string
		expiresAt time.Time
		expected  bool
	}{
		{
			name:      "valid token",
			expiresAt: now.Add(1 * time.Hour),
			expected:  true,
		},
		{
			name:      "expired token",
			expiresAt: now.Add(-1 * time.Hour),
			expected:  false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			token := &Token{
				ExpiresAt: test.expiresAt,
			}
			
			result := token.IsValid()
			if result != test.expected {
				t.Errorf("IsValid() = %v, expected %v", result, test.expected)
			}
		})
	}
}