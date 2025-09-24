package models

import (
	"testing"
)

func TestUser_SetPassword(t *testing.T) {
	user := &User{}
	password := "testpassword123"
	
	err := user.SetPassword(password)
	if err != nil {
		t.Fatalf("SetPassword() failed: %v", err)
	}
	
	if user.Password == "" {
		t.Error("Password should be set")
	}
	
	if user.Password == password {
		t.Error("Password should be hashed, not plain text")
	}
}

func TestUser_CheckPassword(t *testing.T) {
	user := &User{}
	password := "testpassword123"
	
	// Устанавливаем пароль
	err := user.SetPassword(password)
	if err != nil {
		t.Fatalf("SetPassword() failed: %v", err)
	}
	
	// Проверяем правильный пароль
	if !user.CheckPassword(password) {
		t.Error("CheckPassword() should return true for correct password")
	}
	
	// Проверяем неправильный пароль
	if user.CheckPassword("wrongpassword") {
		t.Error("CheckPassword() should return false for incorrect password")
	}
	
	// Проверяем пустой пароль
	if user.CheckPassword("") {
		t.Error("CheckPassword() should return false for empty password")
	}
}

func TestUser_GetFullName(t *testing.T) {
	tests := []struct {
		name      string
		firstName string
		lastName  string
		username  string
		expected  string
	}{
		{
			name:      "both names provided",
			firstName: "John",
			lastName:  "Doe",
			username:  "johndoe",
			expected:  "John Doe",
		},
		{
			name:      "only first name",
			firstName: "John",
			lastName:  "",
			username:  "johndoe",
			expected:  "johndoe",
		},
		{
			name:      "only last name",
			firstName: "",
			lastName:  "Doe",
			username:  "johndoe",
			expected:  "johndoe",
		},
		{
			name:      "no names",
			firstName: "",
			lastName:  "",
			username:  "johndoe",
			expected:  "johndoe",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			user := &User{
				FirstName: test.firstName,
				LastName:  test.lastName,
				Username:  test.username,
			}
			
			result := user.GetFullName()
			if result != test.expected {
				t.Errorf("GetFullName() = %s, expected %s", result, test.expected)
			}
		})
	}
}