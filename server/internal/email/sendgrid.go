package email

import (
	"errors"
	"fmt"

	sendgrid "github.com/sendgrid/sendgrid-go"
	"github.com/sendgrid/sendgrid-go/helpers/mail"
)

// SendGridSender delivers emails through SendGrid's REST API.
type SendGridSender struct {
	client   *sendgrid.Client
	fromName string
	from     string
}

func NewSendGridSender(apiKey, fromEmail, fromName string) (*SendGridSender, error) {
	if apiKey == "" {
		return nil, errors.New("sendgrid api key is required")
	}
	if fromEmail == "" {
		return nil, errors.New("sendgrid from email is required")
	}
	client := sendgrid.NewSendClient(apiKey)
	if fromName == "" {
		fromName = "HR REC AI"
	}
	return &SendGridSender{
		client:   client,
		fromName: fromName,
		from:     fromEmail,
	}, nil
}

func (s *SendGridSender) SendMagicLink(to, subject, body string) error {
	if to == "" {
		return errors.New("recipient email is required")
	}
	from := mail.NewEmail(s.fromName, s.from)
	toAddr := mail.NewEmail("", to)
	message := mail.NewV3MailInit(from, subject, toAddr, mail.NewContent("text/plain", body))
	resp, err := s.client.Send(message)
	if err != nil {
		return err
	}
	if resp.StatusCode >= 400 {
		return fmt.Errorf("sendgrid error: status=%d body=%s", resp.StatusCode, resp.Body)
	}
	return nil
}
