package email

import (
	"fmt"
	"log"
)

// Sender abstracts email delivery.
type Sender interface {
	SendMagicLink(to, subject, body string) error
}

// LogSender is a development sender that writes email payloads to stdout.
type LogSender struct{}

func (LogSender) SendMagicLink(to, subject, body string) error {
	log.Printf("sending email to %s: %s\n%s", to, subject, body)
	return nil
}

// BuildMagicLinkEmail composes a simple magic link message body.
func BuildMagicLinkEmail(brand, magicLink, device, location string) (string, string) {
	subject := fmt.Sprintf("%s secure login link", brand)
	body := fmt.Sprintf(`Hi,

Click to finish signing in: %s

Device: %s
Location: %s

If you did not request this link please secure your account.
`, magicLink, device, location)
	return subject, body
}
