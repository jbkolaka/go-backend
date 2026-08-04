package email

import (
	"crypto/rand"
	"crypto/tls"
	"fmt"
	"log"
	"net/smtp"
	"os"
)

type Config struct {
	Host     string
	Port     string
	Username string
	Password string
	From     string
}

type Service struct {
	config *Config
}

func NewService() *Service {
	config := &Config{
		Host:     getEnv("SMTP_HOST", ""),
		Port:     getEnv("SMTP_PORT", "587"),
		Username: getEnv("SMTP_USERNAME", ""),
		Password: getEnv("SMTP_PASSWORD", ""),
		From:     getEnv("SMTP_FROM", ""),
	}

	if config.Host == "" || config.Username == "" {
		log.Println("📧 Email service running in console mode (no SMTP configured)")
	}

	return &Service{config: config}
}

func NewServiceWithConfig(config *Config) *Service {
	return &Service{config: config}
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

func (s *Service) sendEmail(to, subject, body string) error {
	if s.config == nil || s.config.Host == "" {
		log.Printf("📧 [EMAIL] To: %s", to)
		log.Printf("📧 [EMAIL] Subject: %s", subject)
		log.Printf("📧 [EMAIL] Body: %s", body)
		log.Println("📧 [EMAIL] (Email not sent - SMTP not configured)")
		return nil
	}

	msg := []byte(fmt.Sprintf(
		"To: %s\r\n"+
			"Subject: %s\r\n"+
			"Content-Type: text/html; charset=UTF-8\r\n"+
			"\r\n"+
			"%s",
		to, subject, body,
	))

	addr := fmt.Sprintf("%s:%s", s.config.Host, s.config.Port)

	if s.config.Username != "" && s.config.Password != "" {
		auth := smtp.PlainAuth("", s.config.Username, s.config.Password, s.config.Host)

		tlsConfig := &tls.Config{
			InsecureSkipVerify: true,
			ServerName:         s.config.Host,
		}

		conn, err := tls.Dial("tcp", addr, tlsConfig)
		if err == nil {
			client, err := smtp.NewClient(conn, s.config.Host)
			if err == nil {
				defer client.Close()

				if err = client.Auth(auth); err == nil {
					if err = client.Mail(s.config.From); err == nil {
						if err = client.Rcpt(to); err == nil {
							w, err := client.Data()
							if err == nil {
								_, err = w.Write(msg)
								if err == nil {
									err = w.Close()
								}
							}
						}
					}
				}

				if err == nil {
					log.Printf("📧 Email sent successfully to %s", to)
					return nil
				}
				log.Printf("TLS send failed: %v, falling back to plain SMTP", err)
			}
		}

		err = smtp.SendMail(addr, auth, s.config.From, []string{to}, msg)
		if err != nil {
			log.Printf("Failed to send email to %s: %v", to, err)
			return err
		}
		log.Printf("📧 Email sent successfully to %s (plain SMTP)", to)
		return nil
	}

	err := smtp.SendMail(addr, nil, s.config.From, []string{to}, msg)
	if err != nil {
		log.Printf("Failed to send email to %s: %v", to, err)
		return err
	}
	log.Printf("📧 Email sent successfully to %s (no auth)", to)
	return nil
}

func (s *Service) SendVerificationEmail(email, otp string) error {
	subject := "Verify Your Email - Auth Service"
	body := fmt.Sprintf(`
		<!DOCTYPE html>
		<html>
		<head>
			<style>
				body { font-family: Arial, sans-serif; }
				.container { max-width: 600px; margin: 0 auto; padding: 20px; }
				.header { background-color: #4CAF50; color: white; padding: 20px; text-align: center; }
				.content { padding: 20px; background-color: #f9f9f9; }
				.otp-box { 
					background-color: #e8f5e9; 
					padding: 20px; 
					text-align: center; 
					font-size: 32px; 
					font-weight: bold;
					letter-spacing: 5px;
					margin: 20px 0;
					border-radius: 5px;
				}
				.footer { text-align: center; color: #666; font-size: 12px; }
			</style>
		</head>
		<body>
			<div class="container">
				<div class="header"><h2>Email Verification</h2></div>
				<div class="content">
					<p>Thank you for registering. Please use the following OTP to verify your email:</p>
					<div class="otp-box">%s</div>
					<p>This OTP will expire in <strong>15 minutes</strong>.</p>
					<p>If you didn't request this, please ignore this email.</p>
				</div>
				<div class="footer"><p>This is an automated message.</p></div>
			</div>
		</body>
		</html>
	`, otp)
	return s.sendEmail(email, subject, body)
}

func (s *Service) SendPasswordResetEmail(email, otp string) error {
	subject := "Password Reset Request - Auth Service"
	body := fmt.Sprintf(`
		<!DOCTYPE html>
		<html>
		<head>
			<style>
				body { font-family: Arial, sans-serif; }
				.container { max-width: 600px; margin: 0 auto; padding: 20px; }
				.header { background-color: #ff9800; color: white; padding: 20px; text-align: center; }
				.content { padding: 20px; background-color: #f9f9f9; }
				.otp-box { 
					background-color: #fff3e0; 
					padding: 20px; 
					text-align: center; 
					font-size: 32px; 
					font-weight: bold;
					letter-spacing: 5px;
					margin: 20px 0;
					border-radius: 5px;
				}
				.warning { color: #d32f2f; font-weight: bold; }
				.footer { text-align: center; color: #666; font-size: 12px; }
			</style>
		</head>
		<body>
			<div class="container">
				<div class="header"><h2>Password Reset</h2></div>
				<div class="content">
					<p>We received a request to reset your password. Use the following OTP:</p>
					<div class="otp-box">%s</div>
					<p>This OTP will expire in <strong>15 minutes</strong>.</p>
					<p class="warning">If you didn't request this, please ignore this email.</p>
				</div>
				<div class="footer"><p>This is an automated message.</p></div>
			</div>
		</body>
		</html>
	`, otp)
	return s.sendEmail(email, subject, body)
}

func (s *Service) SendWelcomeEmail(email, firstName string) error {
	subject := "Welcome to Auth Service!"
	body := fmt.Sprintf(`
		<!DOCTYPE html>
		<html>
		<head>
			<style>
				body { font-family: Arial, sans-serif; }
				.container { max-width: 600px; margin: 0 auto; padding: 20px; }
				.header { background-color: #2196F3; color: white; padding: 20px; text-align: center; }
				.content { padding: 20px; background-color: #f9f9f9; }
				.footer { text-align: center; color: #666; font-size: 12px; }
			</style>
		</head>
		<body>
			<div class="container">
				<div class="header"><h2>Welcome!</h2></div>
				<div class="content">
					<p>Hello <strong>%s</strong>,</p>
					<p>Welcome to our service! We're excited to have you on board.</p>
					<p>Your account has been successfully verified.</p>
				</div>
				<div class="footer"><p>This is an automated message.</p></div>
			</div>
		</body>
		</html>
	`, firstName)
	return s.sendEmail(email, subject, body)
}

func (s *Service) SendPasswordChangedEmail(email string) error {
	subject := "Password Changed Successfully"
	body := `
		<!DOCTYPE html>
		<html>
		<head>
			<style>
				body { font-family: Arial, sans-serif; }
				.container { max-width: 600px; margin: 0 auto; padding: 20px; }
				.header { background-color: #4CAF50; color: white; padding: 20px; text-align: center; }
				.content { padding: 20px; background-color: #f9f9f9; }
				.success { color: #4CAF50; font-weight: bold; }
				.warning { color: #d32f2f; }
				.footer { text-align: center; color: #666; font-size: 12px; }
			</style>
		</head>
		<body>
			<div class="container">
				<div class="header"><h2>Password Changed</h2></div>
				<div class="content">
					<p>Hello,</p>
					<p class="success">Your password has been successfully changed.</p>
					<p>If you didn't make this change, please contact support immediately.</p>
				</div>
				<div class="footer"><p>This is an automated message.</p></div>
			</div>
		</body>
		</html>
	`
	return s.sendEmail(email, subject, body)
}
