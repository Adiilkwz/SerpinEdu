package email

import (
	"context"
	"fmt"
	"net/url"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth/internal/domain"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/auth/internal/usecase"
	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/mailer"
)

type Sender interface {
	Send(ctx context.Context, m mailer.Message) error
}

type Confirmations struct {
	sender  Sender
	baseURL string
}

func NewConfirmations(sender Sender, baseURL string) *Confirmations {
	return &Confirmations{sender: sender, baseURL: baseURL}
}

const (
	subjectEN = "Confirm your email in SerpinEdu"
	textEN    = `Hello, %s!

To confirm your email, open this link:
%s

The link works for 24 hours. If you did not sign up for SerpinEdu, just ignore this email.
`
	subjectRU = "Подтвердите email в SerpinEdu"
	textRU    = `Здравствуйте, %s!

Чтобы подтвердить email, откройте ссылку:
%s

Ссылка действует 24 часа. Если вы не регистрировались в SerpinEdu, просто не отвечайте на это письмо.
`
)

func (c *Confirmations) SendConfirmation(ctx context.Context, to usecase.Contact, token string) error {
	locale, subject, text := domain.LanguageEnglish, subjectEN, textEN
	if to.Language == domain.LanguageRussian {
		locale, subject, text = domain.LanguageRussian, subjectRU, textRU
	}
	link := c.baseURL + "/" + locale + "/confirm-email?token=" + url.QueryEscape(token)
	return c.sender.Send(ctx, mailer.Message{To: to.Email, Subject: subject, Text: fmt.Sprintf(text, to.Name, link)})
}
