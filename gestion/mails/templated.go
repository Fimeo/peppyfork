package mails

import (
	"go.laravel.com/mail"
)

// Templated is an email written by the box in Communication → E-mails, already filled in...
type Templated struct {
	Subject    string
	Paragraphs []string
	ButtonText string
	ButtonURL  string
	BoxName    string
	Footer     string
}

func (m Templated) Build() mail.Message {
	return mail.Message{
		Subject: m.Subject,
		View:    "mails.templated",
		Data:    m,
	}
}
