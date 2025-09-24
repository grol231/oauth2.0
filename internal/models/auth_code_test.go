package models

import (
	"testing"
	"time"
)

func TestAuthCode_IsExpired(t *testing.T) {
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
			authCode := &AuthCode{
				ExpiresAt: test.expiresAt,
			}
			
			result := authCode.IsExpired()
			if result != test.expected {
				t.Errorf("IsExpired() = %v, expected %v", result, test.expected)
			}
		})
	}
}

func TestAuthCode_IsValid(t *testing.T) {
	now := time.Now()
	
	tests := []struct {
		name      string
		expiresAt time.Time
		isUsed    bool
		expected  bool
	}{
		{
			name:      "valid code",
			expiresAt: now.Add(1 * time.Hour),
			isUsed:    false,
			expected:  true,
		},
		{
			name:      "expired code",
			expiresAt: now.Add(-1 * time.Hour),
			isUsed:    false,
			expected:  false,
		},
		{
			name:      "used code",
			expiresAt: now.Add(1 * time.Hour),
			isUsed:    true,
			expected:  false,
		},
		{
			name:      "expired and used code",
			expiresAt: now.Add(-1 * time.Hour),
			isUsed:    true,
			expected:  false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			authCode := &AuthCode{
				ExpiresAt: test.expiresAt,
				IsUsed:    test.isUsed,
			}
			
			result := authCode.IsValid()
			if result != test.expected {
				t.Errorf("IsValid() = %v, expected %v", result, test.expected)
			}
		})
	}
}

func TestAuthCode_HasScope(t *testing.T) {
	authCode := &AuthCode{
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
		result := authCode.HasScope(test.scope)
		if result != test.expected {
			t.Errorf("HasScope(%s) = %v, expected %v", test.scope, result, test.expected)
		}
	}
}

func TestAuthCode_MarkAsUsed(t *testing.T) {
	authCode := &AuthCode{
		IsUsed: false,
	}
	
	authCode.MarkAsUsed()
	
	if !authCode.IsUsed {
		t.Error("MarkAsUsed() should set IsUsed to true")
	}
}