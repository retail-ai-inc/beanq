package auth

import (
	"errors"

	"github.com/retail-ai-inc/beanq/v4/helper/bjwt"
	"github.com/retail-ai-inc/beanq/v4/helper/ui"
	"github.com/sendgrid/sendgrid-go/helpers/mail"
)

func Verify(auth string, ui ui.Ui) (*bjwt.Claim, error) {
	token, err := bjwt.ParseHsToken(auth, []byte(ui.JwtKey))
	if err != nil {
		return nil, err
	}
	if token.ExpiresAt == nil || token.Issuer != ui.Issuer || token.Subject != ui.Subject {
		return nil, errors.New("invalid session claims")
	}
	if token.UserName == "" {
		return nil, errors.New("missing token subject")
	}
	if token.UserName != ui.Root.UserName {
		if _, err := mail.ParseEmail(token.UserName); err != nil {
			return nil, err
		}
	}
	return token, nil
}
