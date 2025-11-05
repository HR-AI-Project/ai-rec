package sms

import "log"

type Sender interface {
	SendMagicLink(to, body string) error
}

type LogSender struct{}

func (LogSender) SendMagicLink(to, body string) error {
	log.Printf("sending sms to %s: %s", to, body)
	return nil
}
