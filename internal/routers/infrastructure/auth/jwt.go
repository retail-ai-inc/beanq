package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/retail-ai-inc/beanq/v4/helper/bjwt"
	"github.com/retail-ai-inc/beanq/v4/helper/ui"
	"github.com/sendgrid/sendgrid-go/helpers/mail"
)

func Issue(config ui.Ui, name string, ttl time.Duration) (string, time.Time, error) {
	expires := jwt.NewNumericDate(time.Now().Add(ttl))
	claim := bjwt.Claim{UserName: name, RegisteredClaims: jwt.RegisteredClaims{
		Issuer: config.Issuer, Subject: config.Subject, ExpiresAt: expires,
	}}
	token, err := bjwt.MakeHsToken(claim, []byte(config.JwtKey))
	return token, expires.Time, err
}

func Verify(auth string, ui ui.Ui) (*bjwt.Claim, error) {
	token, err := bjwt.ParseHsToken(auth, []byte(ui.JwtKey))
	if err != nil {
		return nil, err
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
