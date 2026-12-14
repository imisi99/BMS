package core

import (
	"fmt"
	"log"
	"net"
	"net/smtp"
	"os"
)

// Mailer sends transactional email. The password-reset flow depends on it.
type Mailer interface {
	SendPasswordReset(email, code string) error
}

// LogMailer is the development fallback used when no SMTP server is
// configured: it prints the code to the server log instead of sending mail.
type LogMailer struct{}

func (LogMailer) SendPasswordReset(email, code string) error {
	log.Printf("[DEV MAILER: SMTP not configured] Password reset OTP for %s: %s (valid 10 minutes)", email, code)
	return nil
}

// SMTPMailer sends mail through a real SMTP server configured by env vars.
type SMTPMailer struct {
	Host     string
	Port     string
	Username string
	Password string
	From     string
}

func (m SMTPMailer) SendPasswordReset(email, code string) error {
	from := m.From
	if from == "" {
		from = "no-reply@bms.local"
	}
	msg := fmt.Sprintf(
		"From: %s\r\nTo: %s\r\nSubject: BMS password reset code\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n"+
			"Your BMS password reset code is: %s\r\n\r\n"+
			"It expires in 10 minutes. If you did not request a password reset, ignore this email.\r\n",
		from, email, code,
	)

	var auth smtp.Auth
	if m.Username != "" {
		auth = smtp.PlainAuth("", m.Username, m.Password, m.Host)
	}
	addr := net.JoinHostPort(m.Host, m.Port)
	return smtp.SendMail(addr, auth, from, []string{email}, []byte(msg))
}

// NewMailerFromEnv returns an SMTPMailer when SMTP_HOST is set, otherwise
// the log-based development mailer.
func NewMailerFromEnv() Mailer {
	host := os.Getenv("SMTP_HOST")
	if host == "" {
		return LogMailer{}
	}
	port := os.Getenv("SMTP_PORT")
	if port == "" {
		port = "587"
	}
	return SMTPMailer{
		Host:     host,
		Port:     port,
		Username: os.Getenv("SMTP_USERNAME"),
		Password: os.Getenv("SMTP_PASSWORD"),
		From:     os.Getenv("SMTP_FROM"),
	}
}
