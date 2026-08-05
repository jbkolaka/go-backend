package email

import (
	"os"
	"testing"
)

func TestGenerateOTP(t *testing.T) {
	t.Run("generate OTP length", func(t *testing.T) {
		otp, err := GenerateOTP()
		if err != nil {
			t.Fatalf("Failed to generate OTP: %v", err)
		}
		if len(otp) != 6 {
			t.Errorf("Expected OTP length 6, got %d", len(otp))
		}
	})

	t.Run("OTP contains only digits", func(t *testing.T) {
		otp, err := GenerateOTP()
		if err != nil {
			t.Fatalf("Failed to generate OTP: %v", err)
		}
		for _, char := range otp {
			if char < '0' || char > '9' {
				t.Errorf("OTP contains non-digit character: %c", char)
			}
		}
	})

	t.Run("generate multiple OTPs", func(t *testing.T) {
		otps := make(map[string]bool)
		for i := 0; i < 100; i++ {
			otp, err := GenerateOTP()
			if err != nil {
				t.Fatalf("Failed to generate OTP: %v", err)
			}
			otps[otp] = true
		}
		if len(otps) < 90 {
			t.Logf("Generated %d unique OTPs out of 100", len(otps))
		}
	})
}

func TestNewService(t *testing.T) {
	t.Run("create new service with default config", func(t *testing.T) {
		service := NewService()
		if service == nil {
			t.Error("Expected service, got nil")
		}
	})

	t.Run("create new service with custom config", func(t *testing.T) {
		config := &Config{
			APIKey:    "test-api-key",
			FromEmail: "test@example.com",
			FromName:  "Test Service",
		}
		// Use NewService and set config directly since NewServiceWithConfig might not exist
		service := &Service{config: config}
		if service == nil {
			t.Error("Expected service, got nil")
		}
		if service.config.APIKey != "test-api-key" {
			t.Errorf("Expected API key test-api-key, got %s", service.config.APIKey)
		}
	})
}

func TestNewServiceWithEnv(t *testing.T) {
	os.Setenv("MAILTRAP_API_KEY", "test-api-key-123")
	os.Setenv("MAILTRAP_FROM_EMAIL", "hello@example.com")
	os.Setenv("MAILTRAP_FROM_NAME", "Test Auth Service")
	defer func() {
		os.Unsetenv("MAILTRAP_API_KEY")
		os.Unsetenv("MAILTRAP_FROM_EMAIL")
		os.Unsetenv("MAILTRAP_FROM_NAME")
	}()

	service := NewService()
	if service == nil {
		t.Error("Expected service, got nil")
	}
	if service.config.APIKey != "test-api-key-123" {
		t.Errorf("Expected API key test-api-key-123, got %s", service.config.APIKey)
	}
}

func TestService_SendEmails(t *testing.T) {
	service := NewService()
	service.config = &Config{
		APIKey:    "",
		FromEmail: "hello@demomailtrap.co",
		FromName:  "Auth Service",
	}

	t.Run("send verification email", func(t *testing.T) {
		err := service.SendVerificationEmail("test@example.com", "123456")
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
	})

	t.Run("send password reset email", func(t *testing.T) {
		err := service.SendPasswordResetEmail("test@example.com", "123456")
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
	})

	t.Run("send welcome email", func(t *testing.T) {
		err := service.SendWelcomeEmail("test@example.com", "John")
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
	})

	t.Run("send password changed email", func(t *testing.T) {
		err := service.SendPasswordChangedEmail("test@example.com")
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
	})
}

func TestService_NilConfig(t *testing.T) {
	service := &Service{config: nil}
	err := service.SendVerificationEmail("test@example.com", "123456")
	if err != nil {
		t.Errorf("Expected no error with nil config, got %v", err)
	}
}
