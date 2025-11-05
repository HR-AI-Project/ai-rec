package sms

import (
	"errors"
	"fmt"

	twilio "github.com/twilio/twilio-go"
	openapi "github.com/twilio/twilio-go/rest/api/v2010"
)

type TwilioSender struct {
	client *twilio.RestClient
	from   string
}

func NewTwilioSender(accountSID, authToken, from string) (*TwilioSender, error) {
	if accountSID == "" || authToken == "" {
		return nil, errors.New("twilio credentials are required")
	}
	if from == "" {
		return nil, errors.New("twilio from number is required")
	}
	client := twilio.NewRestClientWithParams(twilio.ClientParams{
		Username: accountSID,
		Password: authToken,
	})
	return &TwilioSender{
		client: client,
		from:   from,
	}, nil
}

func (s *TwilioSender) SendMagicLink(to, body string) error {
	if to == "" {
		return errors.New("recipient phone number is required")
	}
	params := &openapi.CreateMessageParams{}
	params.SetTo(to)
	params.SetFrom(s.from)
	params.SetBody(body)
	resp, err := s.client.Api.CreateMessage(params)
	if err != nil {
		return err
	}
	if resp.Status != nil && (*resp.Status == "failed" || *resp.Status == "undelivered") {
		return fmt.Errorf("twilio delivery failed: status=%s", *resp.Status)
	}
	return nil
}
