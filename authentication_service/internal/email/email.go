package email

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

type Config struct {
	APIKey    string
	FromEmail string
	FromName  string
}

type Service struct {
	config *Config
	client *http.Client
}

type MailtrapRequest struct {
	From     MailtrapFrom `json:"from"`
	To       []MailtrapTo `json:"to"`
	Subject  string       `json:"subject"`
	Text     string       `json:"text"`
	HTML     string       `json:"html"`
	Category string       `json:"category"`
}

type MailtrapFrom struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

type MailtrapTo struct {
	Email string `json:"email"`
}

func NewService() *Service {
	config := &Config{
		APIKey:    getEnv("MAILTRAP_API_KEY", ""),
		FromEmail: getEnv("MAILTRAP_FROM_EMAIL", "hello@demomailtrap.co"),
		FromName:  getEnv("MAILTRAP_FROM_NAME", "Auth Service"),
	}

	if config.APIKey == "" {
		log.Println("📧 Email service running in console mode (no Mailtrap API key configured)")
	}

	return &Service{
		config: config,
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func GenerateOTP() (string, error) {
	bytes := make([]byte, 3)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", int(bytes[0])<<16|int(bytes[1])<<8|int(bytes[2]))[:6], nil
}

func (s *Service) sendEmail(to, subject, textBody, htmlBody string) error {
	if s.config == nil || s.config.APIKey == "" {
		log.Printf("📧 [EMAIL] To: %s", to)
		log.Printf("📧 [EMAIL] Subject: %s", subject)
		log.Printf("📧 [EMAIL] Text Body: %s", textBody)
		log.Printf("📧 [EMAIL] HTML Body: %s", htmlBody)
		log.Println("📧 [EMAIL] (Email not sent - Mailtrap API key not configured)")
		return nil
	}

	mailtrapReq := MailtrapRequest{
		From: MailtrapFrom{
			Email: s.config.FromEmail,
			Name:  s.config.FromName,
		},
		To: []MailtrapTo{
			{Email: to},
		},
		Subject:  subject,
		Text:     textBody,
		HTML:     htmlBody,
		Category: "Integration Test",
	}

	jsonData, err := json.Marshal(mailtrapReq)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %v", err)
	}

	req, err := http.NewRequest("POST", "https://send.api.mailtrap.io/api/send", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %v", err)
	}

	req.Header.Set("Authorization", "Bearer "+s.config.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send email: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %v", err)
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("Mailtrap API error: %s - %s", resp.Status, string(body))
	}

	log.Printf("📧 Email sent successfully to %s via Mailtrap", to)
	return nil
}

func (s *Service) SendVerificationEmail(email, otp string) error {
	subject := "Verify Your Email - Auth Service"
	textBody := fmt.Sprintf("Your OTP: %s. This will expire in 15 minutes.", otp)
	htmlBody := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head><style>
body { font-family: Arial; }
.otp-box { font-size: 32px; font-weight: bold; padding: 20px; background: #e8f5e9; }
</style></head>
<body>
<h2>Email Verification</h2>
<p>Your OTP: <div class="otp-box">%s</div></p>
<p>This OTP will expire in 15 minutes.</p>
</body>
</html>`, otp)
	return s.sendEmail(email, subject, textBody, htmlBody)
}

func (s *Service) SendPasswordResetEmail(email, otp string) error {
	subject := "Password Reset Request - Auth Service"
	textBody := fmt.Sprintf("Your password reset OTP: %s. This will expire in 15 minutes.", otp)
	htmlBody := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head><style>
body { font-family: Arial; }
.otp-box { font-size: 32px; font-weight: bold; padding: 20px; background: #fff3e0; }
</style></head>
<body>
<h2>Password Reset</h2>
<p>Your OTP: <div class="otp-box">%s</div></p>
<p>This OTP will expire in 15 minutes.</p>
</body>
</html>`, otp)
	return s.sendEmail(email, subject, textBody, htmlBody)
}

func (s *Service) SendWelcomeEmail(email, firstName string) error {
	subject := "Welcome to Auth Service!"
	textBody := fmt.Sprintf("Welcome %s! Your account has been verified.", firstName)
	htmlBody := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<body>
<h2>Welcome %s!</h2>
<p>Your account has been successfully verified.</p>
</body>
</html>`, firstName)
	return s.sendEmail(email, subject, textBody, htmlBody)
}

func (s *Service) SendPasswordChangedEmail(email string) error {
	subject := "Password Changed Successfully"
	textBody := "Your password has been changed successfully."
	htmlBody := `
<!DOCTYPE html>
<html>
<body>
<h2>Password Changed</h2>
<p>Your password has been changed successfully.</p>
</body>
</html>`
	return s.sendEmail(email, subject, textBody, htmlBody)
}
