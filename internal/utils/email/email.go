package email

import (
	"bytes"
	"crypto/tls"
	"fmt"
	"html/template"
	"net"
	"net/smtp"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/1kulture/1kulture-backend/internal/config"
	appLogger "github.com/1kulture/1kulture-backend/internal/utils/logger"
)

type EmailService struct {
	config *config.EmailConfig
}

type EmailData struct {
	To       string
	Subject  string
	Template string
	Data     interface{}
}

var builtinTemplates = map[string]string{
	"verification": `<!DOCTYPE html>
<html><body style="font-family: Arial, sans-serif; color: #1a1a1a; line-height: 1.6;">
<h2>Verify your {{.AppName}} email</h2>
<p>Use the 4-digit verification code below to activate your account:</p>
<p style="font-size: 28px; font-weight: bold; letter-spacing: 6px;">{{.Code}}</p>
<p>If you did not request this code, you can ignore this email.</p>
</body></html>`,
	"password_reset": `<!DOCTYPE html>
<html><body style="font-family: Arial, sans-serif; color: #1a1a1a; line-height: 1.6;">
<h2>Reset your {{.AppName}} password</h2>
<p>Use the 4-digit password reset code below to continue:</p>
<p style="font-size: 28px; font-weight: bold; letter-spacing: 6px;">{{.Code}}</p>
<p>If you did not request a password reset, you can ignore this email.</p>
</body></html>`,
}

func NewEmailService(cfg *config.EmailConfig) *EmailService {
	return &EmailService{
		config: cfg,
	}
}

func (s *EmailService) loadTemplate(name string) (*template.Template, error) {
	if s.config != nil && s.config.TemplatesPath != "" {
		templatePath := filepath.Join(s.config.TemplatesPath, name+".html")
		if _, err := os.Stat(templatePath); err == nil {
			tmpl, parseErr := template.ParseFiles(templatePath)
			if parseErr != nil {
				return nil, fmt.Errorf("failed to parse email template: %w", parseErr)
			}
			return tmpl, nil
		}
	}

	if raw, ok := builtinTemplates[name]; ok {
		tmpl, err := template.New(name).Parse(raw)
		if err != nil {
			return nil, fmt.Errorf("failed to parse builtin email template: %w", err)
		}
		return tmpl, nil
	}

	return nil, fmt.Errorf("email template not found: %s", name)
}

func (s *EmailService) SendEmail(data EmailData) error {
	tmpl, err := s.loadTemplate(data.Template)
	if err != nil {
		return err
	}

	// Execute template
	var body bytes.Buffer
	if err := tmpl.Execute(&body, data.Data); err != nil {
		return fmt.Errorf("failed to execute email template: %w", err)
	}

	// In development, just log the email
	if os.Getenv("ENVIRONMENT") == "development" {
		appLogger.WithFields(map[string]interface{}{
			"to":       data.To,
			"subject":  data.Subject,
			"template": data.Template,
		}).Info("Development mode: Email would be sent")

		// Save to file for testing
		devEmailPath := filepath.Join("logs", "emails")
		if err := os.MkdirAll(devEmailPath, 0755); err == nil {
			emailFile := filepath.Join(devEmailPath, fmt.Sprintf("%s_%s.html", time.Now().Format("20060102_150405"), data.Template))
			if err := os.WriteFile(emailFile, body.Bytes(), 0644); err == nil {
				appLogger.Info("Development email saved to: ", emailFile)
			}
		}
		return nil
	}

	if s.config == nil || s.config.SMTPHost == "" || s.config.FromAddress == "" {
		return fmt.Errorf("SMTP is not configured")
	}

	msg := buildMessage(s.config.FromName, s.config.FromAddress, data.To, data.Subject, body.String())
	if err := s.sendSMTPWithTimeout(data.To, []byte(msg), 5*time.Second); err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	appLogger.WithFields(map[string]interface{}{
		"to":       data.To,
		"subject":  data.Subject,
		"template": data.Template,
	}).Info("Email sent successfully")

	return nil
}

func (s *EmailService) sendSMTPWithTimeout(to string, msg []byte, timeout time.Duration) error {
	port := s.config.SMTPPort
	if port <= 0 {
		port = 587
	}
	addr := net.JoinHostPort(s.config.SMTPHost, strconv.Itoa(port))

	var conn net.Conn
	var err error
	if port == 465 {
		conn, err = tls.DialWithDialer(&net.Dialer{Timeout: timeout}, "tcp", addr, &tls.Config{
			ServerName: s.config.SMTPHost,
		})
	} else {
		conn, err = net.DialTimeout("tcp", addr, timeout)
	}
	if err != nil {
		return err
	}
	_ = conn.SetDeadline(time.Now().Add(timeout * 2))

	client, err := smtp.NewClient(conn, s.config.SMTPHost)
	if err != nil {
		_ = conn.Close()
		return err
	}
	defer func() { _ = client.Close() }()

	if port != 465 {
		if ok, _ := client.Extension("STARTTLS"); ok {
			if err := client.StartTLS(&tls.Config{ServerName: s.config.SMTPHost}); err != nil {
				return err
			}
		}
	}

	if s.config.SMTPUsername != "" || s.config.SMTPPassword != "" {
		auth := smtp.PlainAuth("", s.config.SMTPUsername, s.config.SMTPPassword, s.config.SMTPHost)
		if err := client.Auth(auth); err != nil {
			return err
		}
	}

	if err := client.Mail(s.config.FromAddress); err != nil {
		return err
	}
	if err := client.Rcpt(to); err != nil {
		return err
	}
	wc, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := wc.Write(msg); err != nil {
		_ = wc.Close()
		return err
	}
	if err := wc.Close(); err != nil {
		return err
	}
	return client.Quit()
}

func (s *EmailService) SendVerificationEmail(to, code string) error {
	return s.SendEmail(EmailData{
		To:       to,
		Subject:  "Verify Your Email - 1Kulture",
		Template: "verification",
		Data: map[string]interface{}{
			"Code":    code,
			"Email":   to,
			"AppName": "1Kulture",
		},
	})
}

func (s *EmailService) SendPasswordResetEmail(to, code string) error {
	return s.SendEmail(EmailData{
		To:       to,
		Subject:  "Reset Your Password - 1Kulture",
		Template: "password_reset",
		Data: map[string]interface{}{
			"Code":    code,
			"Email":   to,
			"AppName": "1Kulture",
		},
	})
}

func buildMessage(fromName, fromAddress, to, subject, body string) string {
	msg := fmt.Sprintf("From: %s <%s>\r\n", fromName, fromAddress)
	msg += fmt.Sprintf("To: %s\r\n", to)
	msg += fmt.Sprintf("Subject: %s\r\n", subject)
	msg += "MIME-version: 1.0;\r\n"
	msg += "Content-Type: text/html; charset=\"UTF-8\";\r\n"
	msg += "\r\n"
	msg += body
	return msg
}
